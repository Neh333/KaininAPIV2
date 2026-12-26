package service

import (
	"context"
	"encoding/json"
	"testing"

	squareSDK "github.com/square/square-go-sdk/v5"
	squarecore "github.com/square/square-go-sdk/v5/core"
	"github.com/square/square-go-sdk/v5/option"
)

type catalogPage = squarecore.Page[*string, *squareSDK.CatalogObject, *squareSDK.ListCatalogResponse]

type fakeCatalog struct {
	pages []string
}

func (f *fakeCatalog) List(context.Context, *squareSDK.ListCatalogRequest, ...option.RequestOption) (*catalogPage, error) {
	return f.page(0)
}

func (f *fakeCatalog) page(index int) (*catalogPage, error) {
	if index == len(f.pages) {
		return nil, squarecore.ErrNoPages
	}
	var response squareSDK.ListCatalogResponse
	if err := json.Unmarshal([]byte(f.pages[index]), &response); err != nil {
		return nil, err
	}
	return &catalogPage{
		Results:      response.Objects,
		NextPageFunc: func(context.Context) (*catalogPage, error) { return f.page(index + 1) },
	}, nil
}

type fakeInventory struct {
	responses []string
}

func (f *fakeInventory) BatchGetCounts(context.Context, *squareSDK.BatchGetInventoryCountsRequest, ...option.RequestOption) (*squareSDK.BatchGetInventoryCountsResponse, error) {
	var response squareSDK.BatchGetInventoryCountsResponse
	err := json.Unmarshal([]byte(f.responses[0]), &response)
	f.responses = f.responses[1:]
	return &response, err
}

// The item's option, category and image arrive on a later page.
var catalogPages = []string{
	`{"objects":[{"type":"ITEM","id":"SHIRT","item_data":{"name":"Shirt","image_ids":["IMG","BACK"],"reporting_category":{"id":"CAT"},
		"variations":[{"type":"ITEM_VARIATION","id":"SHIRT-S","item_variation_data":{"name":"Small","sku":"S1","price_money":{"amount":1500,"currency":"USD"},
			"item_option_values":[{"item_option_id":"SIZE","item_option_value_id":"SMALL"},{"item_option_id":"COLOR","item_option_value_id":"BLACK"}]}}]}}]}`,
	`{"objects":[
		{"type":"ITEM_OPTION","id":"SIZE","item_option_data":{"name":"Size","values":[{"type":"ITEM_OPTION_VAL","id":"SMALL","item_option_value_data":{"name":"S"}}]}},
		{"type":"ITEM_OPTION","id":"COLOR","item_option_data":{"name":"Color","values":[{"type":"ITEM_OPTION_VAL","id":"BLACK","item_option_value_data":{"name":"Black"}}]}},
		{"type":"CATEGORY","id":"CAT","category_data":{"name":"Tops"}},
		{"type":"IMAGE","id":"IMG","image_data":{"url":"https://example.com/shirt.png"}},
		{"type":"IMAGE","id":"BACK","image_data":{"url":"https://example.com/shirt-back.png"}}]}`,
}

func TestListItemsJoinsEveryCatalogPage(t *testing.T) {
	service := NewSquareService(nil, &fakeCatalog{pages: catalogPages}, nil)

	items, err := service.listItems(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].Variations) != 1 {
		t.Fatalf("unexpected items: %+v", items)
	}
	service.rememberImages(items)
	if items[0].Category != "Tops" || len(service.Images("SHIRT")) != 2 {
		t.Fatalf("category and images not resolved: %+v", items[0])
	}
	want := squareVariation{ID: "SHIRT-S", SKU: "S1", PriceCents: 1500, OptionType: "Size / Color", OptionValue: "S / Black"}
	if items[0].Variations[0] != want {
		t.Fatalf("variation = %+v, want %+v", items[0].Variations[0], want)
	}
}

func TestInStockCountsTotalsLocationsAcrossPages(t *testing.T) {
	service := NewSquareService(nil, nil, &fakeInventory{responses: []string{
		`{"counts":[{"catalog_object_id":"SHIRT-S","quantity":"3","location_id":"A"}],"cursor":"next"}`,
		`{"counts":[{"catalog_object_id":"SHIRT-S","quantity":"4","location_id":"B"}]}`,
	}})

	stock, err := service.inStockCounts(context.Background(), []string{"SHIRT-S"})
	if err != nil {
		t.Fatal(err)
	}
	if stock["SHIRT-S"] != 7 {
		t.Fatalf("stock = %d, want 7", stock["SHIRT-S"])
	}
}

func TestProcessWebhookQueuesOneSyncForABurst(t *testing.T) {
	service := NewSquareService(nil, nil, nil)

	for _, eventType := range []string{"payment.created", "inventory.count.updated", "catalog.version.updated", "inventory.count.updated"} {
		if err := service.ProcessWebhook(context.Background(), SquareWebhookEvent{Type: eventType}); err != nil {
			t.Fatal(err)
		}
	}
	if queued := len(service.syncRequests); queued != 1 {
		t.Fatalf("queued syncs = %d, want 1", queued)
	}
}
