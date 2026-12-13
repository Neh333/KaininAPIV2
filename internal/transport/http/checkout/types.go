package checkout

// This file contains DTOS (essintally), commands, and queries no CQRS please

type CheckoutRequest struct {
	Bag            CheckoutBag      `json:"bag"`
	PaymentMethod  string           `json:"paymentMethod"`
	IdempotencyKey string           `json:"idempotencyKey"`
	Customer       CheckoutCustomer `json:"customer"`
}

type CheckoutCustomer struct {
	FirstName   string          `json:"firstName"`
	LastName    string          `json:"lastName"`
	Email       string          `json:"email"`
	PhoneNumber string          `json:"phoneNumber"`
	Address     CheckoutAddress `json:"address"`
}

type CheckoutAddress struct {
	AddressLine1 string  `json:"addressLine1"`
	AddressLine2 *string `json:"addressLine2"`
	City         string  `json:"city"`
	State        string  `json:"state"`
	ZipCode      string  `json:"zipCode"`
	Country      string  `json:"country"`
	Phone        string  `json:"phone"`
}

type CheckOutShippingRequest struct {
	Address CheckoutAddress `json:"address"`
	Bag     CheckoutBag     `json:"bag"`
}

type CheckoutResponse struct {
	SquareCustomerProfileID string `json:"squareCustomerProfileId"`
	OrderCreated            bool   `json:"orderCreated"`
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
