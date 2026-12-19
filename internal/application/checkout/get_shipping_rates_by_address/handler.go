package get_shipping_rates_by_address

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/neh333/KaininAPIV2/internal/model"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Handler struct {
	config *Config
}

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
	if easyPost == nil {
		return Result{}, errors.New("EasyPost client is not configured")
	}
	if bagItems == nil {
		return Result{}, errors.New("bag item reader is not configured")
	}
	if query.BagID <= 0 {
		return Result{}, errors.New("bag ID is required")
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

	length, width, height, weight := mediumParcelDimensions(totalQuantity)
	shipment, err := easyPost.CreateShipmentWithContext(ctx, &easypost.Shipment{
		ToAddress: &easypost.Address{
			Name:    strings.TrimSpace(query.Address.AddressLine1),
			Street1: toAddress.Street1,
			Street2: toAddress.Street2,
			City:    toAddress.City,
			State:   toAddress.State,
			Zip:     toAddress.Zip,
			Country: toAddress.Country,
			Phone:   toAddress.Phone,
		},
		FromAddress: easypostOriginAddress(),
		Parcel: &easypost.Parcel{
			Length: length,
			Width:  width,
			Height: height,
			Weight: weight,
		},
	})
	if err != nil {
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

func easypostOriginAddress() *easypost.Address {
	street := firstNonEmpty(
		os.Getenv("EASYPOST_FROM_ADDRESS_STREET"),
		os.Getenv("EASYPOST_FROM_ADDRESS_Street"),
	)
	street2 := os.Getenv("EASYPOST_FROM_ADDRESS_STREET2")
	return &easypost.Address{
		Company: os.Getenv("EASYPOST_FROM_ADDRESS_COMPANY"),
		Street1: street,
		Street2: street2,
		City: firstNonEmpty(
			os.Getenv("EASYPOST_FROM_ADDRESS_CITY"),
			os.Getenv("EASYPOST_FROM_ADDRESS_City"),
		),
		State: firstNonEmpty(
			os.Getenv("EASYPOST_FROM_ADDRESS_STATE"),
			os.Getenv("EASYPOST_FROM_ADDRESS_State"),
		),
		Zip: firstNonEmpty(
			os.Getenv("EASYPOST_FROM_ADDRESS_ZIP"),
			os.Getenv("EASYPOST_FROM_ADDRESS_Zip"),
		),
		Country: firstNonEmpty(
			os.Getenv("EASYPOST_FROM_ADDRESS_COUNTRY"),
			os.Getenv("EASYPOST_FROM_ADDRESS_Country"),
		),
		Phone: os.Getenv("EASYPOST_FROM_ADDRESS_PHONE"),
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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
