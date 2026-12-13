package checkout

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"github.com/square/square-go-sdk/v5/option"
	"gorm.io/gorm"
)

func TestRegisterRoutesLeavesUnimplementedRoutesExplicit(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, &gorm.DB{}, nil)

	tests := []struct {
		method     string
		path       string
		wantStatus int
	}{
		{method: http.MethodGet, path: "/api/checkout/cart/user/123", wantStatus: http.StatusNotImplemented},
		{method: http.MethodGet, path: "/api/checkout/cart/guest/cart-id", wantStatus: http.StatusNotImplemented},
		{method: http.MethodPost, path: "/api/checkout/addCartItem", wantStatus: http.StatusNotImplemented},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestCheckoutCreatesSquareCustomerProfileForGuest(t *testing.T) {
	squareServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v2/customers/search":
			_, _ = w.Write([]byte(`{"customers":[]}`))
		case "/v2/customers":
			var request struct {
				IdempotencyKey *string `json:"idempotency_key"`
				EmailAddress   *string `json:"email_address"`
				GivenName      *string `json:"given_name"`
				Address        struct {
					AddressLine1 *string `json:"address_line_1"`
					Country      string  `json:"country"`
				} `json:"address"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode Square create request: %v", err)
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			if request.EmailAddress == nil || *request.EmailAddress != "guest@example.com" {
				t.Errorf("email = %v", request.EmailAddress)
			}
			if request.GivenName == nil || *request.GivenName != "Guest" {
				t.Errorf("given name = %v", request.GivenName)
			}
			if request.IdempotencyKey == nil || len(*request.IdempotencyKey) != 45 {
				t.Errorf("idempotency key = %v", request.IdempotencyKey)
			}
			if request.Address.AddressLine1 == nil || *request.Address.AddressLine1 != "12 Main St" ||
				request.Address.Country != "US" {
				t.Errorf("address = %+v", request.Address)
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"customer":{"id":"square-customer-123"}}`))
		default:
			http.Error(w, fmt.Sprintf("unexpected path %s", r.URL.Path), http.StatusNotFound)
		}
	}))
	defer squareServer.Close()

	square := squareclient.NewClient(
		option.WithToken("test-token"),
		option.WithBaseURL(squareServer.URL),
	)
	router := chi.NewRouter()
	RegisterRoutes(router, &gorm.DB{}, square)

	requestBody := `{
		"bag":{"bagId":7,"bagItems":[]},
		"paymentMethod":"source-token",
		"idempotencyKey":"checkout-request-123",
		"customer":{
			"firstName":" Guest ",
			"lastName":" Customer ",
			"email":"guest@example.com",
			"address":{
				"addressLine1":" 12 Main St ",
				"locality":"Seattle",
				"postalCode":"98101",
				"country":"us"
			}
		}
	}`
	request := httptest.NewRequest(http.MethodPost, "/api/checkout", strings.NewReader(requestBody))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
	var result CheckoutResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.SquareCustomerProfileID != "square-customer-123" || result.OrderCreated {
		t.Fatalf("response = %+v", result)
	}
}

func TestCheckoutRejectsInvalidRequestBodies(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, &gorm.DB{}, nil)

	tests := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{"bag":`},
		{name: "unknown field", body: `{"unknown":true}`},
		{name: "multiple values", body: `{} {}`},
		{name: "oversized body", body: `{"padding":"` + strings.Repeat("x", maxCheckoutRequestBody) + `"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/checkout", bytes.NewBufferString(tt.body))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			wantStatus := http.StatusBadRequest
			if tt.name == "oversized body" {
				wantStatus = http.StatusRequestEntityTooLarge
			}
			if response.Code != wantStatus {
				t.Fatalf("expected status %d, got %d", wantStatus, response.Code)
			}
		})
	}
}

func TestValidateCheckoutCustomerNormalizesAndRejectsBadAddress(t *testing.T) {
	profile := CheckoutCustomer{
		FirstName: " Guest ",
		LastName:  " Customer ",
		Email:     "guest@example.com",
		Address: CheckoutAddress{
			AddressLine1: " 12 Main St ",
			Locality:     " Seattle ",
			PostalCode:   " 98101 ",
			Country:      " us ",
		},
	}
	if err := validateCheckoutCustomer(&profile); err != nil {
		t.Fatalf("expected valid profile: %v", err)
	}
	if profile.FirstName != "Guest" || profile.Address.AddressLine1 != "12 Main St" ||
		profile.Address.Country != "US" {
		t.Fatalf("profile was not normalized: %+v", profile)
	}

	profile.Address.Country = "USA"
	if err := validateCheckoutCustomer(&profile); err == nil {
		t.Fatal("expected invalid country to be rejected")
	}
}

func TestDecodeCheckoutRequest(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/checkout",
		bytes.NewBufferString(`{"bag":{"bagId":7,"bagItems":[{"bagId":7,"productVariantId":15,"quantity":3}]},"paymentMethod":"square-source-token","idempotencyKey":"request-123","customer":{"firstName":"A","lastName":"B","email":"a@example.com","address":{"addressLine1":"1 Main","locality":"Seattle","postalCode":"98101","country":"US"}}}`),
	)

	decoded, err := decodeCheckoutRequest(httptest.NewRecorder(), request)
	if err != nil {
		t.Fatal(err)
	}

	if decoded.Bag.BagID != 7 || len(decoded.Bag.BagItems) != 1 {
		t.Fatalf("decoded bag = %#v", decoded.Bag)
	}
	item := decoded.Bag.BagItems[0]
	if item.BagID != 7 || item.ProductVariantID != 15 || item.Quantity != 3 {
		t.Fatalf("decoded bag item = %#v", item)
	}
	if decoded.PaymentMethod != "square-source-token" ||
		decoded.IdempotencyKey != "request-123" ||
		decoded.Customer.Email != "a@example.com" {
		t.Fatalf("decoded request = %#v", decoded)
	}
}

func TestDecodeCheckoutAddress(t *testing.T) {
	validBody := `{"addressLine1":"1 Main","locality":"Seattle","postalCode":"98101","country":"US"}`
	request := httptest.NewRequest(http.MethodGet, "/api/checkout/shippingRates", bytes.NewBufferString(validBody))

	decoded, err := decodeCheckoutAddress(httptest.NewRecorder(), request)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.AddressLine1 != "1 Main" || decoded.Locality != "Seattle" ||
		decoded.PostalCode != "98101" || decoded.Country != "US" {
		t.Fatalf("decoded address = %#v", decoded)
	}

	oversizedBody := `{"padding":"` + strings.Repeat("x", maxCheckoutRequestBody) + `"}`
	request = httptest.NewRequest(http.MethodGet, "/api/checkout/shippingRates", bytes.NewBufferString(oversizedBody))
	_, err = decodeCheckoutAddress(httptest.NewRecorder(), request)
	var maxBytesError *http.MaxBytesError
	if !errors.As(err, &maxBytesError) {
		t.Fatalf("expected MaxBytesError, got %v", err)
	}
}
