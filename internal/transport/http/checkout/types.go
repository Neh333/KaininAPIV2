package checkout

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
	AddressLine1                 string `json:"addressLine1"`
	AddressLine2                 string `json:"addressLine2"`
	Locality                     string `json:"locality"`
	AdministrativeDistrictLevel1 string `json:"administrativeDistrictLevel1"`
	PostalCode                   string `json:"postalCode"`
	Country                      string `json:"country"`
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
	BagItemID        int64 `json:"bagItemId"`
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
