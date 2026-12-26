package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/sirupsen/logrus"
	squareSDK "github.com/square/square-go-sdk/v5"
	squarecore "github.com/square/square-go-sdk/v5/core"
	"github.com/square/square-go-sdk/v5/option"
	"gorm.io/gorm"
)

const (
	syncTimeout   = 30 * time.Minute
	retryDelay    = 30 * time.Second
	maxRetryDelay = time.Hour
	// Square's limit for one inventory count request.
	countBatchSize = 1000
)

type CatalogLister interface {
	List(context.Context, *squareSDK.ListCatalogRequest, ...option.RequestOption) (*squarecore.Page[*string, *squareSDK.CatalogObject, *squareSDK.ListCatalogResponse], error)
}

type InventoryCounter interface {
	BatchGetCounts(context.Context, *squareSDK.BatchGetInventoryCountsRequest, ...option.RequestOption) (*squareSDK.BatchGetInventoryCountsResponse, error)
}

type SquareService struct {
	db           *gorm.DB
	catalog      CatalogLister
	inventory    InventoryCounter
	syncRequests chan struct{}

	// All photo URLs by Square item ID; the database stores only the first.
	imagesMu sync.RWMutex
	images   map[string][]string
}

func NewSquareService(db *gorm.DB, catalog CatalogLister, inventory InventoryCounter) *SquareService {
	return &SquareService{
		db:           db,
		catalog:      catalog,
		inventory:    inventory,
		syncRequests: make(chan struct{}, 1),
	}
}

type SquareWebhookEvent struct {
	Type string `json:"type"`
}

type squareItem struct {
	ID          string
	Name        string
	Description string
	Category    string
	ImageURLs   []string
	Variations  []squareVariation
}

type squareVariation struct {
	ID          string
	SKU         string
	PriceCents  int64
	OptionType  string
	OptionValue string
}

func (i squareItem) mainImage() string {
	if len(i.ImageURLs) == 0 {
		return ""
	}
	return i.ImageURLs[0]
}

// Images returns an item's photo URLs as of the last catalog sync.
func (s *SquareService) Images(squareID string) []string {
	s.imagesMu.RLock()
	defer s.imagesMu.RUnlock()
	return s.images[squareID]
}

func (s *SquareService) rememberImages(items []squareItem) {
	images := make(map[string][]string, len(items))
	for _, item := range items {
		images[item.ID] = item.ImageURLs
	}
	s.imagesMu.Lock()
	defer s.imagesMu.Unlock()
	s.images = images
}

// ProcessWebhook only queues a sync, because Square expects a reply within seconds.
func (s *SquareService) ProcessWebhook(_ context.Context, event SquareWebhookEvent) error {
	switch strings.ToLower(event.Type) {
	case "inventory.count.updated", "catalog.version.updated":
		s.RequestSync()
	}
	return nil
}

// RequestSync queues a full catalog sync without blocking.
func (s *SquareService) RequestSync() {
	select {
	case s.syncRequests <- struct{}{}:
	default: // A queued sync will also pick up this change.
	}
}

// Run performs queued syncs one at a time, retrying failures, until ctx is cancelled.
func (s *SquareService) Run(ctx context.Context) {
	var retry <-chan time.Time
	delay := retryDelay
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.syncRequests:
		case <-retry:
		}
		if err := s.SyncCatalog(ctx); err != nil {
			logrus.WithError(err).Errorf("Square catalog sync failed; retrying in %s", delay)
			retry = time.After(delay)
			delay = min(delay*2, maxRetryDelay)
			continue
		}
		retry, delay = nil, retryDelay
	}
}

// SyncCatalog makes the products in the database match the whole Square catalog.
func (s *SquareService) SyncCatalog(ctx context.Context) error {
	if s.db == nil || s.catalog == nil || s.inventory == nil {
		return errors.New("Square catalog sync is not configured")
	}
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()

	items, err := s.listItems(ctx)
	if err != nil {
		return err
	}
	s.rememberImages(items)
	if len(items) == 0 {
		// Guards against marking everything out of stock with the wrong account.
		logrus.Warn("Square catalog has no items; leaving products unchanged")
		return nil
	}

	var variationIDs []string
	for _, item := range items {
		for _, variation := range item.Variations {
			variationIDs = append(variationIDs, variation.ID)
		}
	}
	stock, err := s.inStockCounts(ctx, variationIDs)
	if err != nil {
		return err
	}

	var failures []error
	for _, item := range items {
		if err := s.syncItem(ctx, item, stock); err != nil {
			failures = append(failures, fmt.Errorf("sync Square item %s: %w", item.ID, err))
		}
	}
	if err := s.markRemovedProductsOutOfStock(ctx, items); err != nil {
		failures = append(failures, fmt.Errorf("update removed products: %w", err))
	}
	if len(failures) > 0 {
		return errors.Join(failures...)
	}

	logrus.WithFields(logrus.Fields{"items": len(items), "variations": len(variationIDs)}).Info("Square catalog synced")
	return nil
}

func (s *SquareService) listItems(ctx context.Context) ([]squareItem, error) {
	types := "ITEM,ITEM_OPTION,CATEGORY,IMAGE"
	page, err := s.catalog.List(ctx, &squareSDK.ListCatalogRequest{Types: &types})

	var objects []*squareSDK.CatalogObject
	for err == nil {
		objects = append(objects, page.Results...)
		page, err = page.GetNextPage(ctx)
	}
	if !errors.Is(err, squarecore.ErrNoPages) {
		return nil, fmt.Errorf("list Square catalog: %w", err)
	}
	return catalogItems(objects), nil
}

// inStockCounts totals each variation's stock across all locations.
func (s *SquareService) inStockCounts(ctx context.Context, variationIDs []string) (map[string]int64, error) {
	totals := make(map[string]float64)
	for batch := range slices.Chunk(variationIDs, countBatchSize) {
		request := &squareSDK.BatchGetInventoryCountsRequest{
			CatalogObjectIDs: batch,
			States:           []squareSDK.InventoryState{squareSDK.InventoryStateInStock},
		}
		for {
			response, err := s.inventory.BatchGetCounts(ctx, request)
			if err != nil {
				return nil, fmt.Errorf("get Square inventory counts: %w", err)
			}
			for _, count := range response.GetCounts() {
				id := stringPointer(count.CatalogObjectID)
				quantity, err := strconv.ParseFloat(stringPointer(count.Quantity), 64)
				if id != "" && err == nil {
					totals[id] += quantity
				}
			}
			cursor := response.GetCursor()
			if stringPointer(cursor) == "" {
				break
			}
			request.Cursor = cursor
		}
	}

	stock := make(map[string]int64, len(totals))
	for id, total := range totals {
		stock[id] = int64(math.Floor(total))
	}
	return stock, nil
}

func (s *SquareService) syncItem(ctx context.Context, item squareItem, stock map[string]int64) error {
	if item.ID == "" || item.Name == "" {
		return errors.New("Square ITEM is missing its ID or name")
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		product, err := findOrCreateProduct(tx, item)
		if err != nil {
			return err
		}

		variationIDs := make([]string, 0, len(item.Variations))
		for _, variation := range item.Variations {
			variationIDs = append(variationIDs, variation.ID)
		}
		if err := removeMissingProductVariations(tx, product.ProductID, variationIDs); err != nil {
			return err
		}

		optionTypes := make(map[string]model.OptionType)
		optionValues := make(map[string]model.OptionValue)
		for _, variation := range item.Variations {
			productOptionID := int64(0)
			typeName := truncate(variation.OptionType, 50)
			valueName := truncate(variation.OptionValue, 50)
			if typeName != "" && valueName != "" {
				optionType, err := findOrCreateOptionType(tx, optionTypes, typeName)
				if err != nil {
					return err
				}
				optionValue, err := findOrCreateOptionValue(tx, optionValues, optionType, valueName)
				if err != nil {
					return err
				}
				productOption, err := findOrCreateProductOption(tx, product.ProductID, optionValue.OptionValueID)
				if err != nil {
					return err
				}
				productOptionID = productOption.ProductOptionID
			}

			available, hasAvailable := stock[variation.ID]
			if err := upsertProductVariation(tx, product, variation, productOptionID, available, hasAvailable); err != nil {
				return err
			}
		}
		return nil
	})
}

// markRemovedProductsOutOfStock keeps deleted Square items, which orders may
// reference, but stops them from being sold.
func (s *SquareService) markRemovedProductsOutOfStock(ctx context.Context, items []squareItem) error {
	listed := make(map[string]bool, len(items))
	for _, item := range items {
		listed[item.ID] = true
	}

	db := s.db.WithContext(ctx)
	var products []model.Product
	if err := db.Where("SquareID <> ''").Find(&products).Error; err != nil {
		return err
	}
	var removed []int64
	for _, product := range products {
		if !listed[product.SquareID] {
			removed = append(removed, product.ProductID)
		}
	}
	if len(removed) == 0 {
		return nil
	}
	return db.Model(&model.ProductVariation{}).
		Where("ProductID IN ?", removed).
		Updates(map[string]any{"Available": 0, "InStock": false}).Error
}

func findOrCreateProduct(tx *gorm.DB, item squareItem) (model.Product, error) {
	name := truncate(item.Name, 255)
	description := item.Description
	category := truncate(item.Category, 100)
	price := float64(0)
	if len(item.Variations) > 0 {
		price = float64(item.Variations[0].PriceCents) / 100
	}

	var product model.Product
	err := tx.Where("SquareID = ?", item.ID).First(&product).Error
	switch {
	case err == nil:
		if len(item.Variations) == 0 {
			price = product.Price
		}
		// Keep stored values when Square has none.
		if category == "" {
			category = product.Category
		}
		imageURI := item.mainImage()
		if imageURI == "" {
			imageURI = product.ImageURI
		}
		if err := tx.Model(&product).Updates(map[string]any{
			"Name":        name,
			"Description": description,
			"Price":       price,
			"Category":    category,
			"image_uri":   imageURI,
		}).Error; err != nil {
			return model.Product{}, err
		}
		product.Name = name
		product.Description = description
		product.Price = price
		product.Category = category
		product.ImageURI = imageURI
		return product, nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return model.Product{}, err
	}

	if category == "" {
		category = "Uncategorized"
	}
	product = model.Product{
		SquareID:    item.ID,
		Name:        name,
		Description: description,
		Price:       price,
		Category:    category,
		ImageURI:    item.mainImage(),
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

func removeMissingProductVariations(tx *gorm.DB, productID int64, incomingIDs []string) error {
	var existing []model.ProductVariation
	if err := tx.Where("ProductID = ?", productID).Find(&existing).Error; err != nil {
		return err
	}

	for _, variation := range existing {
		if slices.Contains(incomingIDs, variation.SquareID) {
			continue
		}
		// Variations in bags or orders cannot be deleted.
		var references int64
		for _, table := range []string{"BagItems", "OrderItems"} {
			var count int64
			if err := tx.Table(table).Where("ProductVariantID = ?", variation.ProductVariationID).Count(&count).Error; err != nil {
				return err
			}
			references += count
		}
		var err error
		if references > 0 {
			err = tx.Model(&variation).Updates(map[string]any{"Available": 0, "InStock": false}).Error
		} else {
			err = tx.Delete(&variation).Error
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func upsertProductVariation(
	tx *gorm.DB,
	product model.Product,
	variation squareVariation,
	productOptionID int64,
	available int64,
	hasAvailable bool,
) error {
	if variation.ID == "" {
		return errors.New("Square ITEM_VARIATION is missing its ID")
	}

	sku := truncate(variation.SKU, 80)
	price := float64(variation.PriceCents) / 100

	var existing model.ProductVariation
	err := tx.Where("SquareID = ?", variation.ID).First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if !hasAvailable {
		available = existing.Available
	}
	inStock := available > existing.Allocated

	if err == nil {
		fields := map[string]any{
			"ProductID":       product.ProductID,
			"SKU":             sku,
			"ProductOptionID": nil,
			"Price":           price,
			"Available":       available,
			"InStock":         inStock,
		}
		if productOptionID != 0 {
			fields["ProductOptionID"] = productOptionID
		}
		return tx.Model(&existing).Updates(fields).Error
	}

	created := model.ProductVariation{
		ProductID:       product.ProductID,
		SKU:             sku,
		Available:       available,
		InStock:         inStock,
		SquareID:        variation.ID,
		ProductOptionID: productOptionID,
		Price:           price,
	}
	if productOptionID == 0 {
		// Store NULL: 0 violates the foreign key to ProductOptions.
		return tx.Omit("ProductOptionID").Create(&created).Error
	}
	return tx.Create(&created).Error
}

func catalogItems(objects []*squareSDK.CatalogObject) []squareItem {
	optionNames := make(map[string]string)
	optionValueNames := make(map[string]string)
	categoryNames := make(map[string]string)
	imageURLs := make(map[string]string)
	for _, object := range objects {
		switch {
		case object == nil:
		case object.ItemOption != nil && object.ItemOption.ItemOptionData != nil:
			data := object.ItemOption.ItemOptionData
			optionNames[object.ItemOption.ID] = stringPointer(data.Name)
			for _, value := range data.Values {
				if value != nil && value.ItemOptionVal != nil && value.ItemOptionVal.ItemOptionValueData != nil {
					optionValueNames[value.ItemOptionVal.ID] = stringPointer(value.ItemOptionVal.ItemOptionValueData.Name)
				}
			}
		case object.Category != nil && object.Category.CategoryData != nil:
			categoryNames[stringPointer(object.Category.ID)] = stringPointer(object.Category.CategoryData.Name)
		case object.Image != nil && object.Image.ImageData != nil:
			imageURLs[object.Image.ID] = stringPointer(object.Image.ImageData.URL)
		}
	}

	var items []squareItem
	for _, object := range objects {
		if object == nil || object.Item == nil || object.Item.ItemData == nil {
			continue
		}
		data := object.Item.ItemData
		item := squareItem{
			ID:          object.Item.ID,
			Name:        stringPointer(data.Name),
			Description: stringPointer(data.Description),
		}
		category := data.ReportingCategory
		if category == nil && len(data.Categories) > 0 {
			category = data.Categories[0]
		}
		if category != nil {
			item.Category = categoryNames[stringPointer(category.ID)]
		}
		for _, imageID := range data.ImageIDs {
			if url := imageURLs[imageID]; url != "" {
				item.ImageURLs = append(item.ImageURLs, url)
			}
		}

		for _, variationObject := range data.Variations {
			if variationObject == nil || variationObject.ItemVariation == nil || variationObject.ItemVariation.ItemVariationData == nil {
				continue
			}
			variationData := variationObject.ItemVariation.ItemVariationData
			variation := squareVariation{
				ID:          variationObject.ItemVariation.ID,
				SKU:         stringPointer(variationData.Sku),
				OptionType:  "Variant",
				OptionValue: strings.TrimSpace(stringPointer(variationData.Name)),
			}
			if money := variationData.PriceMoney; money != nil && money.Amount != nil {
				variation.PriceCents = *money.Amount
			}
			var optionTypes, optionValues []string
			for _, value := range variationData.ItemOptionValues {
				if value == nil {
					continue
				}
				optionID := stringPointer(value.ItemOptionID)
				typeName := optionNames[optionID]
				if typeName == "" {
					typeName = optionID
				}
				valueName := optionValueNames[stringPointer(value.ItemOptionValueID)]
				if typeName != "" && valueName != "" {
					optionTypes = append(optionTypes, typeName)
					optionValues = append(optionValues, valueName)
				}
			}
			// A variation has one product option, so combine all of Square's.
			if len(optionValues) > 0 {
				variation.OptionType = strings.Join(optionTypes, " / ")
				variation.OptionValue = strings.Join(optionValues, " / ")
			}
			item.Variations = append(item.Variations, variation)
		}
		items = append(items, item)
	}
	return items
}

func truncate(value string, limit int) string {
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func stringPointer(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
