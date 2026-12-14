package create_checkout

type Command struct {
	IdempotencyKey string
	Customer       Customer
}

type Customer struct {
	FirstName   string
	LastName    string
	Email       string
	PhoneNumber string
	Address     Address
}

type Address struct {
	AddressLine1 string
	AddressLine2 *string
	City         string
	State        string
	ZipCode      string
	Country      string
	Phone        string
}

type Result struct {
	SquareCustomerProfileID string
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
