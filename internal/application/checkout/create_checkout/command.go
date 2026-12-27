package create_checkout

import commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"

type Command struct {
	UserID         int64
	IdempotencyKey string
	SourceID       string
	ShipmentID     string
	RateID         string
	// ExpectedAmountCents is the total the shopper approved.
	ExpectedAmountCents int64
	Customer            Customer
}

type Customer struct {
	FirstName   string
	LastName    string
	Email       string
	PhoneNumber string
	Address     Address
}

type Address = commonDTOs.Address

type Result struct {
	SquareCustomerProfileID string
	PaymentID               string
	OrderID                 int64
	AmountCents             int64
	Currency                string
	TrackingCode            string
	LabelURL                string
	OrderCreated            bool
}

type Failure struct {
	StatusCode     int
	PublicMessage  string
	Err            error
	MayHaveCharged bool
	PaymentID      string
}

func (e *Failure) Error() string {
	return e.Err.Error()
}

func (e *Failure) Unwrap() error {
	return e.Err
}
