package get_shipping_rates_by_address

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/neh333/KaininAPIV2/internal/common/DTOs"
	"github.com/neh333/KaininAPIV2/internal/model"
)

type testBagItems struct{}

func (testBagItems) GetByBagID(context.Context, int64) ([]model.BagItem, error) {
	return []model.BagItem{{Quantity: 1}}, nil
}

func TestShippingRequiresEasyPostKey(t *testing.T) {
	config := &Config{}
	config.Set(nil, easypost.New(""), testBagItems{})
	_, err := NewHandler(config).Handle(context.Background(), &Query{BagID: 1})
	if !errors.Is(err, ErrShippingNotConfigured) {
		t.Fatalf("error = %v, want shipping not configured", err)
	}
}

func TestShippingHandlerRejectsNonUSBeforeContactingProvider(t *testing.T) {
	config := &Config{}
	config.Set(nil, easypost.New("test-key"), testBagItems{})
	_, err := NewHandler(config).Handle(context.Background(), &Query{
		BagID: 1, RecipientName: "Jane Doe", Address: DTOs.Address{Country: "CA"},
	})
	if err == nil || !strings.Contains(err.Error(), "United States") {
		t.Fatalf("expected US-only error, got %v", err)
	}
}

func TestShippingAddressVerification(t *testing.T) {
	tests := []struct {
		name           string
		response       string
		status         int
		allow          bool
		wantUnverified bool
		wantError      bool
		wantShipment   bool
	}{
		{name: "verified", response: `{"verifications":{"delivery":{"success":true}}}`, status: 200, wantShipment: true},
		{name: "unverified", response: `{"verifications":{"delivery":{"success":false}}}`, status: 200, wantUnverified: true},
		{name: "confirmed", response: `{"verifications":{"delivery":{"success":false}}}`, status: 200, allow: true, wantShipment: true},
		{name: "missing result", response: `{}`, status: 200, allow: true, wantError: true},
		{name: "provider failure", response: `{"error":{"code":"ERROR","message":"unavailable"}}`, status: 500, allow: true, wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shipments := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/addresses":
					var body struct {
						Verify bool `json:"verify"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !body.Verify {
						t.Errorf("verification was not requested: %v", err)
					}
					w.WriteHeader(tt.status)
					_, _ = w.Write([]byte(tt.response))
				case "/shipments":
					shipments++
					var body struct {
						Shipment struct {
							ToAddress struct {
								Name string `json:"name"`
							} `json:"to_address"`
						} `json:"shipment"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Shipment.ToAddress.Name != "Jane Doe" {
						t.Errorf("shipping recipient = %q, error = %v", body.Shipment.ToAddress.Name, err)
					}
					_, _ = w.Write([]byte(`{"id":"shp_test","rates":[{"id":"rate_test","rate":"5.00","carrier":"USPS"}]}`))
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			base, err := url.Parse(server.URL + "/")
			if err != nil {
				t.Fatal(err)
			}
			client := easypost.New("test-key")
			client.BaseURL = base
			config := &Config{}
			config.Set(nil, client, testBagItems{})
			result, err := NewHandler(config).Handle(context.Background(), &Query{
				BagID:           1,
				Address:         DTOs.Address{AddressLine1: "1 Example St", City: "Example", State: "CA", ZipCode: "90001", Country: "US"},
				RecipientName:   "Jane Doe",
				AllowUnverified: tt.allow,
			})
			if errors.Is(err, ErrAddressUnverified) != tt.wantUnverified {
				t.Fatalf("unverified error = %v", err)
			}
			if (err != nil) != (tt.wantUnverified || tt.wantError) {
				t.Fatalf("unexpected error: %v", err)
			}
			if (shipments > 0) != tt.wantShipment {
				t.Fatalf("shipment requests = %d", shipments)
			}
			if tt.wantShipment && len(result.ShippingOptions) != 1 {
				t.Fatalf("shipping options = %v", result.ShippingOptions)
			}
		})
	}
}
