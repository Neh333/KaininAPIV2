package get_shipping_rates_by_address

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"unicode"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/neh333/KaininAPIV2/internal/model"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Handler struct {
	config *Config
}

var (
	ErrAddressUnverified        = errors.New("shipping address could not be verified")
	ErrDestinationPhoneRequired = errors.New("shipping destination phone is required")
	ErrShippingNotConfigured    = errors.New("shipping service is not configured")
)

type Config struct {
	mu       sync.RWMutex
	square   *squareclient.Client
	easypost *easypost.Client
	bagItems BagItemReader
}

func (c *Config) Set(
	square *squareclient.Client,
	easypost *easypost.Client,
	bagItems BagItemReader,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.square = square
	c.easypost = easypost
	c.bagItems = bagItems
}

func (c *Config) get() (
	*squareclient.Client,
	*easypost.Client,
	BagItemReader,
) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.square, c.easypost, c.bagItems
}

type BagItemReader interface {
	GetByBagID(context.Context, int64) ([]model.BagItem, error)
}

func NewHandler(config *Config) *Handler {
	return &Handler{config: config}
}

func (h *Handler) Handle(ctx context.Context, query *Query) (Result, error) {
	_, easyPost, bagItems := h.config.get()
	if easyPost == nil || strings.TrimSpace(easyPost.APIKey) == "" {
		return Result{}, ErrShippingNotConfigured
	}
	if bagItems == nil {
		return Result{}, errors.New("bag item reader is not configured")
	}
	if query.BagID <= 0 {
		return Result{}, errors.New("bag ID is required")
	}
	if !strings.EqualFold(strings.TrimSpace(query.Address.Country), "US") {
		return Result{}, errors.New("shipping is only available in the United States")
	}
	recipientName := strings.TrimSpace(query.RecipientName)
	if !ValidRecipientName(recipientName) {
		return Result{}, errors.New("recipient name is required")
	}

	toAddress, err := query.Address.ToEasyPostAddress()
	if err != nil {
		return Result{}, fmt.Errorf("map destination address: %w", err)
	}
	items, err := bagItems.GetByBagID(ctx, query.BagID)
	if err != nil {
		return Result{}, fmt.Errorf("load bag items: %w", err)
	}
	if len(items) == 0 {
		return Result{}, errors.New("bag is empty")
	}

	totalQuantity := int64(0)
	for _, item := range items {
		if item.Quantity > 0 {
			totalQuantity += item.Quantity
		}
	}
	if totalQuantity <= 0 {
		return Result{}, errors.New("bag has no positive quantities")
	}

	verified, err := easyPost.CreateAddressWithContext(ctx, &easypost.Address{
		Street1: toAddress.Street1,
		Street2: toAddress.Street2,
		City:    toAddress.City,
		State:   toAddress.State,
		Zip:     toAddress.Zip,
		Country: toAddress.Country,
	}, &easypost.CreateAddressOptions{Verify: true})
	if err != nil {
		return Result{}, fmt.Errorf("verify shipping address: %w", err)
	}
	if verified == nil || verified.Verifications == nil || verified.Verifications.Delivery == nil {
		return Result{}, errors.New("EasyPost did not return a delivery verification")
	}
	if !verified.Verifications.Delivery.Success && !query.AllowUnverified {
		return Result{}, ErrAddressUnverified
	}

	length, width, height, weight := mediumParcelDimensions(totalQuantity)
	fromAddress := easypostOriginAddress()
	shipment, err := easyPost.CreateShipmentWithContext(ctx, &easypost.Shipment{
		ToAddress: &easypost.Address{
			Name:    recipientName,
			Street1: toAddress.Street1,
			Street2: toAddress.Street2,
			City:    toAddress.City,
			State:   toAddress.State,
			Zip:     toAddress.Zip,
			Country: toAddress.Country,
			Phone:   toAddress.Phone,
		},
		FromAddress: fromAddress,
		Parcel: &easypost.Parcel{
			Length: length,
			Width:  width,
			Height: height,
			Weight: weight,
		},
	})
	if err != nil {
		if strings.TrimSpace(query.Address.Phone) == "" &&
			destinationPhoneRequired(err, strings.TrimSpace(fromAddress.Phone) != "") {
			return Result{}, fmt.Errorf("%w: %w", ErrDestinationPhoneRequired, err)
		}
		return Result{}, fmt.Errorf("create EasyPost shipment: %w", err)
	}
	if shipment == nil || shipment.ID == "" {
		return Result{}, errors.New("EasyPost did not return a shipment ID")
	}

	options := make([]ShippingOption, 0, len(shipment.Rates))
	for _, rate := range shipment.Rates {
		if rate == nil {
			continue
		}
		options = append(options, ShippingOption{
			ShipmentID:   shipment.ID,
			RateID:       rate.ID,
			Carrier:      rate.Carrier,
			Service:      rate.Service,
			Rate:         rate.Rate,
			Currency:     rate.Currency,
			DeliveryDays: rate.DeliveryDays,
		})
	}
	return Result{ShippingOptions: options}, nil
}

func destinationPhoneRequired(err error, senderHasPhone bool) bool {
	var apiErr *easypost.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "PARAMETER.REQUIRED" ||
		(apiErr.StatusCode != 400 && apiErr.StatusCode != 422) {
		return false
	}
	fields, ok := apiErr.Errors.([]interface{})
	if !ok {
		return false
	}
	for _, field := range fields {
		fieldErr, ok := field.(*easypost.FieldError)
		if !ok || fieldErr == nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(fieldErr.Field))
		name = strings.ReplaceAll(name, "[", ".")
		name = strings.ReplaceAll(name, "]", "")
		if name == "to_address.phone" || name == "shipment.to_address.phone" || (name == "phone" && senderHasPhone) {
			return true
		}
	}
	return false
}

func ValidRecipientName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return false
	}
	for _, char := range name {
		if unicode.IsControl(char) {
			return false
		}
	}
	return true
}

func easypostOriginAddress() *easypost.Address {
	return &easypost.Address{
		Company: os.Getenv("EASYPOST_FROM_ADDRESS_COMPANY"),
		Street1: os.Getenv("EASYPOST_FROM_ADDRESS_STREET"),
		Street2: os.Getenv("EASYPOST_FROM_ADDRESS_STREET2"),
		City:    os.Getenv("EASYPOST_FROM_ADDRESS_CITY"),
		State:   os.Getenv("EASYPOST_FROM_ADDRESS_STATE"),
		Zip:     os.Getenv("EASYPOST_FROM_ADDRESS_ZIP"),
		Country: os.Getenv("EASYPOST_FROM_ADDRESS_COUNTRY"),
		Phone:   os.Getenv("EASYPOST_FROM_ADDRESS_PHONE"),
	}
}

func mediumParcelDimensions(quantity int64) (float64, float64, float64, float64) {
	if quantity <= 3 {
		return 18, 14, 12, 1 + float64(quantity-1)*0.5
	}
	if quantity <= 10 {
		return 24, 18, 18, 2 + float64(quantity-3)*0.5
	}
	return 24, 24, 24, 3 + float64(quantity-10)*0.5
}
