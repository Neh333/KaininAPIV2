package save_shipping_address

import "github.com/neh333/KaininAPIV2/internal/model"

type Address struct {
	AddressLine1                 string
	AddressLine2                 string
	Locality                     string
	AdministrativeDistrictLevel1 string
	PostalCode                   string
	Country                      string
}

type Command struct {
	User    model.User
	Address Address
}

type Result struct {
	Address Address
}
