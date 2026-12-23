package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/sirupsen/logrus"
	squareSDK "github.com/square/square-go-sdk/v5"
	"github.com/square/square-go-sdk/v5/option"
	"gorm.io/gorm"
)

type SquareService struct {
	db      *gorm.DB
	catalog CatalogObjectRetriever
}

type CatalogObjectRetriever interface {
	BatchGet(context.Context, *squareSDK.BatchGetCatalogObjectsRequest, ...option.RequestOption) (*squareSDK.BatchGetCatalogObjectsResponse, error)
}

func NewSquareService(db *gorm.DB, catalog ...CatalogObjectRetriever) *SquareService {
	service := &SquareService{db: db}
	if len(catalog) > 0 {
		service.catalog = catalog[0]
	}
	return service
}

type SquareWebhookEvent struct {
	Type           string                `json:"type"`
	RelatedObjects []SquareCatalogObject `json:"related_objects"`
	Data           struct {
		Object struct {
			InventoryCounts []SquareInventoryCount `json:"inventory_counts"`
			RelatedObjects  []SquareCatalogObject  `json:"related_objects"`
		} `json:"object"`
	} `json:"data"`
}

type SquareCatalogObject struct {
	Type              string                  `json:"type"`
	ID                string                  `json:"id"`
	ItemData          SquareItemData          `json:"item_data"`
	ItemVariationData SquareItemVariationData `json:"item_variation_data"`
}

type SquareItemData struct {
	Name        string                `json:"name"`
	Description string                `json:"description"`
	CategoryID  string                `json:"category_id"`
	ImageURL    string                `json:"image_url"`
	Variations  []SquareCatalogObject `json:"variations"`
	ItemOptions []SquareItemOption    `json:"item_options"`
}

type SquareItemOption struct {
	ItemOptionID string `json:"item_option_id"`
	Name         string `json:"name"`
}

type SquareItemOptionValue struct {
	ItemOptionID      string `json:"item_option_id"`
	ItemOptionValueID string `json:"item_option_value_id"`
	Name              string `json:"name"`
}

type SquareItemVariationData struct {
	Name              string                  `json:"name"`
	Type              string                  `json:"type"`
	SKU               string                  `json:"sku"`
	PriceMoney        SquareMoney             `json:"price_money"`
	AvailableQuantity json.RawMessage         `json:"available_quantity"`
	AllocatedQuantity json.RawMessage         `json:"allocated_quantity"`
	ItemOptionValues  []SquareItemOptionValue `json:"item_option_values"`
}

type SquareMoney struct {
	Amount int64 `json:"amount"`
}

type SquareInventoryCount struct {
	CatalogObjectID string `json:"catalog_object_id"`
	Quantity        string `json:"quantity"`
	State           string `json:"state"`
	IsDeleted       bool   `json:"is_deleted"`
}

func (s *SquareService) ProcessWebhook(ctx context.Context, event SquareWebhookEvent) error {
	if !strings.EqualFold(event.Type, "inventory.count.updated") {
		return nil
	}

	var item *SquareCatalogObject
	for _, related := range event.RelatedObjects {
		if strings.EqualFold(related.Type, "ITEM") {
			item = &related
			break
		}
	}
	if item == nil {
		for _, related := range event.Data.Object.RelatedObjects {
			if strings.EqualFold(related.Type, "ITEM") {
				item = &related
				break
			}
		}
	}
	if item == nil && s.catalog != nil {
		ids := make([]string, 0, len(event.Data.Object.InventoryCounts))
		for _, count := range event.Data.Object.InventoryCounts {
			if count.CatalogObjectID != "" {
				ids = append(ids, count.CatalogObjectID)
			}
		}
		if len(ids) > 0 {
			includeRelated := true
			response, err := s.catalog.BatchGet(ctx, &squareSDK.BatchGetCatalogObjectsRequest{
				ObjectIDs:             ids,
				IncludeRelatedObjects: &includeRelated,
			})
			if err != nil {
				return fmt.Errorf("fetch Square catalog object: %w", err)
			}
			if response != nil {
				fetchedItem := catalogItemFromBatchResponse(response)
				if fetchedItem != nil {
					item = fetchedItem
				}
			}
		}
	}
	if item == nil {
		logrus.WithField("event_type", event.Type).Info("Square webhook has no related ITEM to sync")
		return nil
	}

	return s.syncCatalogItem(ctx, *item, event.Data.Object.InventoryCounts)
}

func (s *SquareService) syncCatalogItem(ctx context.Context, item SquareCatalogObject, counts []SquareInventoryCount) error {
	if item.ID == "" || item.ItemData.Name == "" {
		return errors.New("Square ITEM is missing its ID or name")
	}
	if s.db == nil {
		return errors.New("Square webhook database is not configured")
	}

	countsByVariationID := make(map[string]SquareInventoryCount, len(counts))
	for _, count := range counts {
		if count.CatalogObjectID != "" {
			countsByVariationID[count.CatalogObjectID] = count
		}
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		product, err := findOrCreateProduct(tx, item)
		if err != nil {
			return err
		}

		incomingVariationIDs := make([]string, 0, len(item.ItemData.Variations))
		for _, variation := range item.ItemData.Variations {
			if variation.ID != "" {
				incomingVariationIDs = append(incomingVariationIDs, variation.ID)
			}
		}
		if err := deleteMissingProductVariations(tx, product.ProductID, incomingVariationIDs); err != nil {
			return err
		}

		optionTypes := make(map[string]model.OptionType)
		optionValues := make(map[string]model.OptionValue)
		for _, variation := range item.ItemData.Variations {
			variationData := variation.ItemVariationData
			optionTypeName, optionValueName := optionNames(item.ItemData.ItemOptions, variation, variationData)
			productOptionID := int64(0)
			if optionTypeName != "" && optionValueName != "" {
				optionType, err := findOrCreateOptionType(tx, optionTypes, optionTypeName)
				if err != nil {
					return err
				}
				optionValue, err := findOrCreateOptionValue(tx, optionValues, optionType, optionValueName)
				if err != nil {
					return err
				}
				productOption, err := findOrCreateProductOption(tx, product.ProductID, optionValue.OptionValueID)
				if err != nil {
					return err
				}
				productOptionID = productOption.ProductOptionID
			}

			available, hasAvailable := parseQuantity(variationData.AvailableQuantity)
			allocated, hasAllocated := parseQuantity(variationData.AllocatedQuantity)
			if count, ok := countsByVariationID[variation.ID]; ok {
				switch {
				case count.IsDeleted:
					available, hasAvailable = 0, true
				case count.Quantity != "":
					parsed, err := strconv.ParseInt(strings.TrimSpace(count.Quantity), 10, 64)
					if err == nil {
						available, hasAvailable = parsed, true
					}
				}
			}
			if err := upsertProductVariation(tx, product, variation, productOptionID, available, hasAvailable, allocated, hasAllocated); err != nil {
				return err
			}
		}

		return nil
	})
}

func findOrCreateProduct(tx *gorm.DB, item SquareCatalogObject) (model.Product, error) {
	var product model.Product
	err := tx.Where("SquareID = ?", item.ID).First(&product).Error
	switch {
	case err == nil:
		price := product.Price
		if len(item.ItemData.Variations) > 0 {
			price = float64(item.ItemData.Variations[0].ItemVariationData.PriceMoney.Amount) / 100
		}
		if err := tx.Model(&product).Updates(map[string]any{
			"Name":        item.ItemData.Name,
			"Description": item.ItemData.Description,
			"Price":       price,
			"Category":    item.ItemData.CategoryID,
			"image_uri":   item.ItemData.ImageURL,
		}).Error; err != nil {
			return model.Product{}, err
		}
		product.Name = item.ItemData.Name
		product.Description = item.ItemData.Description
		product.Price = price
		product.Category = item.ItemData.CategoryID
		product.ImageURI = item.ItemData.ImageURL
		return product, nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return model.Product{}, err
	}

	price := float64(0)
	if len(item.ItemData.Variations) > 0 {
		price = float64(item.ItemData.Variations[0].ItemVariationData.PriceMoney.Amount) / 100
	}
	product = model.Product{
		SquareID:    item.ID,
		Name:        item.ItemData.Name,
		Description: item.ItemData.Description,
		Price:       price,
		Category:    item.ItemData.CategoryID,
		ImageURI:    item.ItemData.ImageURL,
	}
	if err := tx.Create(&product).Error; err != nil {
		return model.Product{}, err
	}
	return product, nil
}

func findOrCreateOptionType(tx *gorm.DB, cache map[string]model.OptionType, name string) (model.OptionType, error) {
	cacheKey := strings.ToLower(strings.TrimSpace(name))
	if optionType, ok := cache[cacheKey]; ok {
		return optionType, nil
	}

	var optionType model.OptionType
	err := tx.Where("LOWER(OptionTypeName) = ?", cacheKey).First(&optionType).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		optionType = model.OptionType{OptionTypeName: strings.TrimSpace(name)}
		err = tx.Create(&optionType).Error
	}
	if err != nil {
		return model.OptionType{}, err
	}
	cache[cacheKey] = optionType
	return optionType, nil
}

func findOrCreateOptionValue(tx *gorm.DB, cache map[string]model.OptionValue, optionType model.OptionType, name string) (model.OptionValue, error) {
	cacheKey := fmt.Sprintf("%d:%s", optionType.OptionTypeID, strings.ToLower(strings.TrimSpace(name)))
	if optionValue, ok := cache[cacheKey]; ok {
		return optionValue, nil
	}

	var optionValue model.OptionValue
	err := tx.Where(
		"OptionTypeID = ? AND LOWER(OptionValueName) = ?",
		optionType.OptionTypeID,
		strings.ToLower(strings.TrimSpace(name)),
	).First(&optionValue).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		optionValue = model.OptionValue{
			OptionTypeID:    optionType.OptionTypeID,
			OptionValueName: strings.TrimSpace(name),
		}
		err = tx.Create(&optionValue).Error
	}
	if err != nil {
		return model.OptionValue{}, err
	}
	cache[cacheKey] = optionValue
	return optionValue, nil
}

func findOrCreateProductOption(tx *gorm.DB, productID, optionValueID int64) (model.ProductOption, error) {
	var productOption model.ProductOption
	err := tx.Where("ProductID = ? AND OptionValueID = ?", productID, optionValueID).First(&productOption).Error
	if err == nil {
		return productOption, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ProductOption{}, err
	}

	productOption = model.ProductOption{ProductID: productID, OptionValueID: optionValueID}
	if err := tx.Create(&productOption).Error; err != nil {
		return model.ProductOption{}, err
	}
	return productOption, nil
}

func deleteMissingProductVariations(tx *gorm.DB, productID int64, incomingIDs []string) error {
	var existing []model.ProductVariation
	if err := tx.Where("ProductID = ?", productID).Find(&existing).Error; err != nil {
		return err
	}

	incoming := make(map[string]struct{}, len(incomingIDs))
	for _, id := range incomingIDs {
		incoming[id] = struct{}{}
	}
	for _, variation := range existing {
		if _, ok := incoming[variation.SquareID]; !ok {
			if err := tx.Delete(&variation).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func upsertProductVariation(
	tx *gorm.DB,
	product model.Product,
	variation SquareCatalogObject,
	productOptionID int64,
	available int64,
	hasAvailable bool,
	allocated int64,
	hasAllocated bool,
) error {
	if variation.ID == "" {
		return errors.New("Square ITEM_VARIATION is missing its ID")
	}

	data := variation.ItemVariationData
	fields := map[string]any{
		"ProductID":       product.ProductID,
		"SKU":             data.SKU,
		"ProductOptionID": productOptionID,
		"Price":           float64(data.PriceMoney.Amount) / 100,
	}
	var existing model.ProductVariation
	err := tx.Where("SquareID = ?", variation.ID).First(&existing).Error
	if err == nil {
		if !hasAvailable {
			available = existing.Available
		}
		if !hasAllocated {
			allocated = existing.Allocated
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	fields["Available"] = available
	fields["Allocated"] = allocated
	fields["InStock"] = available > allocated
	if err == nil {
		return tx.Model(&existing).Updates(fields).Error
	}

	created := model.ProductVariation{
		ProductID:       product.ProductID,
		SKU:             data.SKU,
		Available:       available,
		Allocated:       allocated,
		InStock:         available > allocated,
		SquareID:        variation.ID,
		ProductOptionID: productOptionID,
		Price:           float64(data.PriceMoney.Amount) / 100,
	}
	return tx.Create(&created).Error
}

func optionNames(options []SquareItemOption, variation SquareCatalogObject, data SquareItemVariationData) (string, string) {
	if len(data.ItemOptionValues) > 0 {
		value := data.ItemOptionValues[0]
		typeName := ""
		for _, option := range options {
			if option.ItemOptionID == value.ItemOptionID {
				typeName = strings.TrimSpace(option.Name)
				break
			}
		}
		if typeName == "" {
			typeName = strings.TrimSpace(value.ItemOptionID)
		}
		valueName := strings.TrimSpace(value.Name)
		if valueName == "" {
			valueName = strings.TrimSpace(data.Name)
		}
		if typeName != "" && valueName != "" {
			return typeName, valueName
		}
	}

	typeName := strings.TrimSpace(data.Type)
	if typeName == "" {
		typeName = strings.TrimSpace(variation.Type)
	}
	if typeName == "" {
		typeName = "Variant"
	}
	return typeName, strings.TrimSpace(data.Name)
}

func catalogItemFromBatchResponse(response *squareSDK.BatchGetCatalogObjectsResponse) *SquareCatalogObject {
	catalogObjects := append([]*squareSDK.CatalogObject{}, response.GetObjects()...)
	catalogObjects = append(catalogObjects, response.GetRelatedObjects()...)

	optionNamesByID := make(map[string]string)
	optionValueNamesByID := make(map[string]string)
	for _, object := range catalogObjects {
		if object == nil {
			continue
		}
		switch object.GetType() {
		case "ITEM_OPTION":
			if object.ItemOption != nil {
				id := object.ItemOption.ID
				name := ""
				if data := object.ItemOption.ItemOptionData; data != nil {
					name = stringPointer(data.Name)
				}
				if id != "" && name != "" {
					optionNamesByID[id] = name
				}
			}
		case "ITEM_OPTION_VAL":
			if object.ItemOptionVal != nil {
				id := object.ItemOptionVal.ID
				name := ""
				if data := object.ItemOptionVal.ItemOptionValueData; data != nil {
					name = stringPointer(data.Name)
				}
				if id != "" && name != "" {
					optionValueNamesByID[id] = name
				}
			}
		}
	}

	for _, object := range catalogObjects {
		if object == nil || object.GetType() != "ITEM" || object.Item == nil {
			continue
		}
		nested := object.Item
		data := nested.ItemData
		if data == nil {
			continue
		}

		item := &SquareCatalogObject{
			Type: "ITEM",
			ID:   nested.ID,
			ItemData: SquareItemData{
				Name:        stringPointer(data.Name),
				Description: stringPointer(data.Description),
				CategoryID:  stringPointer(data.CategoryID),
				Variations:  make([]SquareCatalogObject, 0, len(data.Variations)),
			},
		}

		for _, itemOption := range data.ItemOptions {
			if itemOption == nil {
				continue
			}
			id := stringPointer(itemOption.ItemOptionID)
			item.ItemData.ItemOptions = append(item.ItemData.ItemOptions, SquareItemOption{
				ItemOptionID: id,
				Name:         optionNamesByID[id],
			})
		}

		for _, variationObject := range data.Variations {
			if variationObject == nil || variationObject.ItemVariation == nil {
				continue
			}
			nestedVariation := variationObject.ItemVariation
			variationData := nestedVariation.ItemVariationData
			if variationData == nil {
				continue
			}

			variation := SquareCatalogObject{
				Type: "ITEM_VARIATION",
				ID:   nestedVariation.ID,
				ItemVariationData: SquareItemVariationData{
					Name: stringPointer(variationData.Name),
					SKU:  stringPointer(variationData.Sku),
				},
			}
			if variationData.PriceMoney != nil {
				if amount := variationData.PriceMoney.Amount; amount != nil {
					variation.ItemVariationData.PriceMoney.Amount = *amount
				}
			}
			for _, optionValue := range variationData.ItemOptionValues {
				if optionValue == nil {
					continue
				}
				optionID := stringPointer(optionValue.ItemOptionID)
				valueID := stringPointer(optionValue.ItemOptionValueID)
				variation.ItemVariationData.ItemOptionValues = append(
					variation.ItemVariationData.ItemOptionValues,
					SquareItemOptionValue{
						ItemOptionID:      optionID,
						ItemOptionValueID: valueID,
						Name:              optionValueNamesByID[valueID],
					},
				)
			}
			item.ItemData.Variations = append(item.ItemData.Variations, variation)
		}
		return item
	}
	return nil
}

func stringPointer(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func parseQuantity(raw json.RawMessage) (int64, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false
	}
	var quantity int64
	if err := json.Unmarshal(raw, &quantity); err == nil {
		return quantity, true
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		var parsed int64
		if _, err := fmt.Sscan(value, &parsed); err == nil {
			return parsed, true
		}
	}
	return 0, false
}
