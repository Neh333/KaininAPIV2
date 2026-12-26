package checkout

import commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"

// This file contains DTOS (essintally), commands, and queries no CQRS please

type CheckoutRequest struct {
	IdempotencyKey      string           `json:"idempotencyKey"`
	SourceID            string           `json:"sourceId"`
	ShipmentID          string           `json:"shipmentId"`
	RateID              string           `json:"rateId"`
	ExpectedAmountCents int64            `json:"expectedAmountCents"`
	Customer            CheckoutCustomer `json:"customer"`
}

type CheckoutCustomer struct {
	FirstName   string          `json:"firstName"`
	LastName    string          `json:"lastName"`
	Email       string          `json:"email"`
	PhoneNumber string          `json:"phoneNumber"`
	Address     CheckoutAddress `json:"address"`
}

type CheckoutAddress = commonDTOs.Address

type ShippingRatesRequest struct {
	Address         CheckoutAddress `json:"address"`
	RecipientName   string          `json:"recipientName"`
	AllowUnverified bool            `json:"allowUnverified"`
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

// ConfigResponse holds the public values the Square Web Payments SDK needs.
type ConfigResponse struct {
	ApplicationID string `json:"applicationId"`
	LocationID    string `json:"locationId"`
	Environment   string `json:"environment"`
}
