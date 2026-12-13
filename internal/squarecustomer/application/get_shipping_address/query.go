package get_shipping_address

import "github.com/neh333/KaininAPIV2/internal/model"

type Address struct {
	AddressLine1                 string
	AddressLine2                 string
	Locality                     string
	AdministrativeDistrictLevel1 string
	PostalCode                   string
	Country                      string
}

type Query struct {
	User model.User
}

type Result struct {
	Address *Address
}
