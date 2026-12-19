package DTOs

import (
	"fmt"

	"github.com/jinzhu/copier"
	squareSDK "github.com/square/square-go-sdk/v5"
)

type Address struct {
	AddressLine1 string  `json:"addressLine1"`
	AddressLine2 *string `json:"addressLine2"`
	City         string  `json:"city"`
	State        string  `json:"state"`
	ZipCode      string  `json:"zipCode"`
	Country      string  `json:"country"`
	Phone        string  `json:"phone"`
}

type SquareAddress struct {
	AddressLine1                 string `json:"addressLine1"`
	AddressLine2                 string `json:"addressLine2"`
	Locality                     string `json:"locality"`
	AdministrativeDistrictLevel1 string `json:"administrativeDistrictLevel1"`
	PostalCode                   string `json:"postalCode"`
	Country                      string `json:"country"`
}

type EasyPostAddress struct {
	Street1 string `json:"street1,omitempty"`
	Street2 string `json:"street2,omitempty"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	Zip     string `json:"zip,omitempty"`
	Country string `json:"country,omitempty"`
	Phone   string `json:"phone,omitempty"`
}

func (address Address) ToSquareAddress() (SquareAddress, error) {
	var result SquareAddress
	err := copier.CopyWithOption(&result, address, copier.Option{
		Converters: []copier.TypeConverter{
			{SrcType: (*string)(nil), DstType: "", Fn: stringValue},
		},
		FieldNameMapping: []copier.FieldNameMapping{
			{
				SrcType: Address{},
				DstType: SquareAddress{},
				Mapping: map[string]string{
					"City":    "Locality",
					"State":   "AdministrativeDistrictLevel1",
					"ZipCode": "PostalCode",
				},
			},
		},
	})
	return result, err
}

func (address Address) ToSquareSDKAddress() (*squareSDK.Address, error) {
	squareAddress, err := address.ToSquareAddress()
	if err != nil {
		return nil, fmt.Errorf("map address to Square address: %w", err)
	}
	return squareAddress.ToSquareSDKAddress()
}

func (address SquareAddress) ToSquareSDKAddress() (*squareSDK.Address, error) {
	var result squareSDK.Address
	err := copier.CopyWithOption(&result, address, copier.Option{
		Converters: []copier.TypeConverter{
			{SrcType: "", DstType: (*string)(nil), Fn: stringPointer},
			{SrcType: "", DstType: (*squareSDK.Country)(nil), Fn: squareCountryPointer},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("map address to Square SDK address: %w", err)
	}
	if result.AddressLine2 != nil && *result.AddressLine2 == "" {
		result.AddressLine2 = nil
	}
	if result.AdministrativeDistrictLevel1 != nil && *result.AdministrativeDistrictLevel1 == "" {
		result.AdministrativeDistrictLevel1 = nil
	}
	return &result, nil
}

func SquareAddressFromSDK(address *squareSDK.Address) (SquareAddress, error) {
	if address == nil {
		return SquareAddress{}, nil
	}

	var result SquareAddress
	err := copier.CopyWithOption(&result, address, copier.Option{
		Converters: []copier.TypeConverter{
			{SrcType: (*string)(nil), DstType: "", Fn: stringValue},
			{SrcType: (*squareSDK.Country)(nil), DstType: "", Fn: squareCountryValue},
		},
	})
	if err != nil {
		return SquareAddress{}, fmt.Errorf("map Square SDK address: %w", err)
	}
	return result, nil
}

func (address Address) ToEasyPostAddress() (EasyPostAddress, error) {
	var result EasyPostAddress
	err := copier.CopyWithOption(&result, address, copier.Option{
		Converters: []copier.TypeConverter{
			{SrcType: (*string)(nil), DstType: "", Fn: stringValue},
		},
		FieldNameMapping: []copier.FieldNameMapping{
			{
				SrcType: Address{},
				DstType: EasyPostAddress{},
				Mapping: map[string]string{
					"AddressLine1": "Street1",
					"AddressLine2": "Street2",
					"ZipCode":      "Zip",
				},
			},
		},
	})
	return result, err
}

func stringPointer(value interface{}) (interface{}, error) {
	text, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("copy string to pointer: expected string, got %T", value)
	}
	return &text, nil
}

func stringValue(value interface{}) (interface{}, error) {
	text, ok := value.(*string)
	if !ok {
		return nil, fmt.Errorf("copy pointer to string: expected *string, got %T", value)
	}
	if text == nil {
		return "", nil
	}
	return *text, nil
}

func squareCountryPointer(value interface{}) (interface{}, error) {
	country, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("copy string to Square country: expected string, got %T", value)
	}
	squareCountry := squareSDK.Country(country)
	return &squareCountry, nil
}

func squareCountryValue(value interface{}) (interface{}, error) {
	country, ok := value.(*squareSDK.Country)
	if !ok {
		return nil, fmt.Errorf("copy Square country to string: expected *square.Country, got %T", value)
	}
	if country == nil {
		return "", nil
	}
	return string(*country), nil
}
