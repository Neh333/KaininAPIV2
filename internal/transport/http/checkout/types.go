package checkout

import commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"

// This file contains DTOS (essintally), commands, and queries no CQRS please

type CheckoutRequest struct {
	Bag            CheckoutBag      `json:"bag"`
	PaymentMethod  string           `json:"paymentMethod"`
	IdempotencyKey string           `json:"idempotencyKey"`
	Customer       CheckoutCustomer `json:"customer"`
	SourceID       string           `json:"sourceId"`
	ShipmentID     string           `json:"shipmentId"`
	RateID         string           `json:"rateId"`
}

type CheckoutCustomer struct {
	FirstName   string          `json:"firstName"`
	LastName    string          `json:"lastName"`
	Email       string          `json:"email"`
	PhoneNumber string          `json:"phoneNumber"`
	Address     CheckoutAddress `json:"address"`
}

type CheckoutAddress = commonDTOs.Address

type CheckOutShippingRequest struct {
	Address CheckoutAddress `json:"address"`
	Bag     CheckoutBag     `json:"bag"`
}

type ShippingRatesRequest struct {
	BagID   int64           `json:"bagId"`
	Address CheckoutAddress `json:"address"`
}

type CheckoutResponse struct {
	SquareCustomerProfileID string `json:"squareCustomerProfileId"`
	PaymentID               string `json:"paymentId"`
	OrderID                 int64  `json:"orderId"`
	AmountCents             int64  `json:"amountCents"`
	Currency                string `json:"currency"`
	TrackingCode            string `json:"trackingCode"`
	LabelURL                string `json:"labelUrl"`
	OrderCreated            bool   `json:"orderCreated"`
}

type LocalDeliveryRequest struct {
	Address string `json:"address"`
}

type CheckoutBag struct {
	BagID    int64             `json:"bagId"`
	BagItems []CheckoutBagItem `json:"bagItems"`
}

type CheckoutBagItem struct {
	BagID            int64 `json:"bagId"`
	ProductVariantID int64 `json:"productVariantId"`
	Quantity         int64 `json:"quantity"`
}

type GetUserBagResponse struct {
	BagID    int64             `json:"bagId"`
	BagItems []CheckoutBagItem `json:"bagItems"`
}

type GetUserBagQueryParams struct {
	UserID string `json:"userId"`
}
