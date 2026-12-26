package get_shipping_rates_by_address

import commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"

type Query struct {
	Address         commonDTOs.Address
	RecipientName   string
	BagID           int64
	AllowUnverified bool
}

type Result struct {
	ShippingOptions []ShippingOption
}

// ShippingOption represents a clean payload to send to your frontend
type ShippingOption struct {
	ShipmentID   string `json:"shipment_id"`
	RateID       string `json:"rate_id"`
	Carrier      string `json:"carrier"`
	Service      string `json:"service"`
	Rate         string `json:"rate"`
	Currency     string `json:"currency"`
	DeliveryDays int    `json:"delivery_days"`
}
