package get_shipping_address

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Handler struct {
	square    *squareclient.Client
	usersRepo *repositories.UserRepository
}

func NewHandler(square *squareclient.Client, usersRepo *repositories.UserRepository) *Handler {
	return &Handler{square: square, usersRepo: usersRepo}
}

func (h *Handler) Handle(ctx context.Context, query *Query) (Result, error) {
	customer, err := squarecustomerService.FindForUser(ctx, h.square, h.usersRepo, query.User)
	if err != nil {
		return Result{}, err
	}
	if customer == nil || customer.Address == nil {
		return Result{}, nil
	}
	address := customer.Address
	country := ""
	if value := address.GetCountry(); value != nil {
		country = string(*value)
	}
	return Result{Address: &Address{
		AddressLine1:                 stringValue(address.GetAddressLine1()),
		AddressLine2:                 stringValue(address.GetAddressLine2()),
		Locality:                     stringValue(address.GetLocality()),
		AdministrativeDistrictLevel1: stringValue(address.GetAdministrativeDistrictLevel1()),
		PostalCode:                   stringValue(address.GetPostalCode()),
		Country:                      country,
	}}, nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
