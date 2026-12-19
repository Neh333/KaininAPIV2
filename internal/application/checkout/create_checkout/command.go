package create_checkout

import commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"

type Command struct {
	IdempotencyKey string
	Customer       Customer
	BagID          int64
	SourceID       string
	ShipmentID     string
	RateID         string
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
	StatusCode    int
	PublicMessage string
	Err           error
}

func (e *Failure) Error() string {
	return e.Err.Error()
}

func (e *Failure) Unwrap() error {
	return e.Err
}
