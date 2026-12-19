package DTOs

import (
	"testing"

	squareSDK "github.com/square/square-go-sdk/v5"
)

func TestAddressToSquareAddress(t *testing.T) {
	addressLine2 := "Suite 2"
	address, err := (Address{
		AddressLine1: "12 Main St",
		AddressLine2: &addressLine2,
		City:         "Seattle",
		State:        "WA",
		ZipCode:      "98101",
		Country:      "US",
		Phone:        "555-0100",
	}).ToSquareAddress()
	if err != nil {
		t.Fatal(err)
	}

	if address.AddressLine1 != "12 Main St" || address.AddressLine2 != "Suite 2" ||
		address.Locality != "Seattle" || address.AdministrativeDistrictLevel1 != "WA" ||
		address.PostalCode != "98101" || address.Country != "US" {
		t.Fatalf("unexpected Square address: %+v", address)
	}
}

func TestSquareAddressSDKMappingsHandleOptionalFields(t *testing.T) {
	squareAddress, err := SquareAddressFromSDK(&squareSDK.Address{})
	if err != nil {
		t.Fatal(err)
	}
	if squareAddress.AddressLine1 != "" || squareAddress.Country != "" {
		t.Fatalf("expected empty optional fields, got %+v", squareAddress)
	}

	squareAddress = SquareAddress{
		AddressLine1: "12 Main St",
		Locality:     "Seattle",
		PostalCode:   "98101",
		Country:      "US",
	}
	squareSDKAddress, err := squareAddress.ToSquareSDKAddress()
	if err != nil {
		t.Fatal(err)
	}
	if squareSDKAddress.GetAddressLine1() == nil || *squareSDKAddress.GetAddressLine1() != "12 Main St" ||
		squareSDKAddress.GetLocality() == nil || *squareSDKAddress.GetLocality() != "Seattle" ||
		squareSDKAddress.GetCountry() == nil || string(*squareSDKAddress.GetCountry()) != "US" {
		t.Fatalf("unexpected Square SDK address: %+v", squareSDKAddress)
	}
	if squareSDKAddress.GetAddressLine2() != nil ||
		squareSDKAddress.GetAdministrativeDistrictLevel1() != nil {
		t.Fatalf("empty optional Square fields should be omitted: %+v", squareSDKAddress)
	}

	squareAddress, err = SquareAddressFromSDK(squareSDKAddress)
	if err != nil {
		t.Fatal(err)
	}
	if squareAddress.AddressLine1 != "12 Main St" || squareAddress.Locality != "Seattle" ||
		squareAddress.AdministrativeDistrictLevel1 != "" || squareAddress.Country != "US" {
		t.Fatalf("unexpected mapped Square address: %+v", squareAddress)
	}
}

func TestAddressToEasyPostAddress(t *testing.T) {
	addressLine2 := "Suite 2"
	address, err := (Address{
		AddressLine1: "12 Main St",
		AddressLine2: &addressLine2,
		City:         "Seattle",
		State:        "WA",
		ZipCode:      "98101",
		Country:      "US",
		Phone:        "555-0100",
	}).ToEasyPostAddress()
	if err != nil {
		t.Fatal(err)
	}

	if address.Street1 != "12 Main St" || address.Street2 != "Suite 2" ||
		address.City != "Seattle" || address.State != "WA" ||
		address.Zip != "98101" || address.Country != "US" ||
		address.Phone != "555-0100" {
		t.Fatalf("unexpected EasyPost address: %+v", address)
	}
}
