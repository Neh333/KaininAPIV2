package DTOs

import "testing"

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

	if address.AddressLine1 == nil || *address.AddressLine1 != "12 Main St" ||
		address.AddressLine2 == nil || *address.AddressLine2 != "Suite 2" ||
		address.Locality == nil || *address.Locality != "Seattle" ||
		address.AdministrativeDistrictLevel1 == nil || *address.AdministrativeDistrictLevel1 != "WA" ||
		address.PostalCode == nil || *address.PostalCode != "98101" ||
		address.Country == nil || *address.Country != "US" {
		t.Fatalf("unexpected Square address: %+v", address)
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
