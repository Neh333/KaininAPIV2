package save_shipping_address

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	squareSDK "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Handler struct {
	square    *squareclient.Client
	usersRepo *repositories.UserRepository
}

func NewHandler(square *squareclient.Client, usersRepo *repositories.UserRepository) *Handler {
	return &Handler{square: square, usersRepo: usersRepo}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (Result, error) {
	customer, err := squarecustomerService.Ensure(
		ctx,
		h.square,
		h.usersRepo,
		&command.User,
		squarecustomerService.Profile{
			FirstName:   command.User.FirstName,
			LastName:    command.User.LastName,
			Email:       command.User.Email,
			PhoneNumber: command.User.PhoneNumber,
			Address:     toSquareAddress(command.Address),
		},
	)
	if err != nil {
		return Result{}, err
	}
	if customer == nil || customer.Address == nil {
		return Result{}, ErrAddressMissing
	}
	address := customer.Address
	country := ""
	if value := address.GetCountry(); value != nil {
		country = string(*value)
	}
	return Result{Address: Address{
		AddressLine1:                 stringValue(address.GetAddressLine1()),
		AddressLine2:                 stringValue(address.GetAddressLine2()),
		Locality:                     stringValue(address.GetLocality()),
		AdministrativeDistrictLevel1: stringValue(address.GetAdministrativeDistrictLevel1()),
		PostalCode:                   stringValue(address.GetPostalCode()),
		Country:                      country,
	}}, nil
}

func toSquareAddress(address Address) *squareSDK.Address {
	country := squareSDK.Country(address.Country)
	return &squareSDK.Address{
		AddressLine1:                 stringPointer(address.AddressLine1),
		AddressLine2:                 optionalString(address.AddressLine2),
		Locality:                     stringPointer(address.Locality),
		AdministrativeDistrictLevel1: optionalString(address.AdministrativeDistrictLevel1),
		PostalCode:                   stringPointer(address.PostalCode),
		Country:                      &country,
	}
}

func stringPointer(value string) *string {
	return &value
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
