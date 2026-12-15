package DTOs

import (
	"fmt"

	"github.com/jinzhu/copier"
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
	AddressLine1                 *string `json:"address_line_1,omitempty"`
	AddressLine2                 *string `json:"address_line_2,omitempty"`
	Locality                     *string `json:"locality,omitempty"`
	AdministrativeDistrictLevel1 *string `json:"administrative_district_level_1,omitempty"`
	PostalCode                   *string `json:"postal_code,omitempty"`
	Country                      *string `json:"country,omitempty"`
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
			{
				SrcType: "",
				DstType: (*string)(nil),
				Fn:      stringPointer,
			},
		},
		FieldNameMapping: []copier.FieldNameMapping{
			{
				SrcType: Address{},
				DstType: SquareAddress{},
				Mapping: map[string]string{
					"AddressLine1": "AddressLine1",
					"AddressLine2": "AddressLine2",
					"City":         "Locality",
					"State":        "AdministrativeDistrictLevel1",
					"ZipCode":      "PostalCode",
					"Country":      "Country",
				},
			},
		},
	})
	return result, err
}

func (address Address) ToEasyPostAddress() (EasyPostAddress, error) {
	var result EasyPostAddress
	err := copier.CopyWithOption(&result, address, copier.Option{
		Converters: []copier.TypeConverter{
			{
				SrcType: (*string)(nil),
				DstType: "",
				Fn:      stringValue,
			},
		},
		FieldNameMapping: []copier.FieldNameMapping{
			{
				SrcType: Address{},
				DstType: EasyPostAddress{},
				Mapping: map[string]string{
					"AddressLine1": "Street1",
					"AddressLine2": "Street2",
					"City":         "City",
					"State":        "State",
					"ZipCode":      "Zip",
					"Country":      "Country",
					"Phone":        "Phone",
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
