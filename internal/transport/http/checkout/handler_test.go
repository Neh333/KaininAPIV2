package checkout

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func TestRegisterRoutes(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, &gorm.DB{})

	tests := []struct {
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{method: http.MethodPost, path: "/api/checkout", body: `{"bag":{"bagId":1,"bagItems":[]},"paymentMethod":"source-token"}`, wantStatus: http.StatusNotImplemented},
		{method: http.MethodGet, path: "/api/checkout/cart/user/123", wantStatus: http.StatusNotImplemented},
		{method: http.MethodGet, path: "/api/checkout/cart/guest/cart-id", wantStatus: http.StatusNotImplemented},
		{method: http.MethodPost, path: "/api/checkout/addCartItem", wantStatus: http.StatusNotImplemented},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestCheckoutRejectsInvalidRequestBodies(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, &gorm.DB{})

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

func TestDecodeCheckoutRequest(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/checkout",
		bytes.NewBufferString(`{"bag":{"bagId":7,"bagItems":[{"bagItemId":2,"bagId":7,"productVariantId":15,"quantity":3}]},"paymentMethod":"square-source-token"}`),
	)

	decoded, err := decodeCheckoutRequest(httptest.NewRecorder(), request)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bag.BagID != 7 || len(decoded.Bag.BagItems) != 1 {
		t.Fatalf("decoded bag = %#v", decoded.Bag)
	}
	item := decoded.Bag.BagItems[0]
	if item.BagItemID != 2 || item.BagID != 7 || item.ProductVariantID != 15 || item.Quantity != 3 {
		t.Fatalf("decoded bag item = %#v", item)
	}
	if decoded.PaymentMethod != "square-source-token" {
		t.Fatalf("payment method = %q", decoded.PaymentMethod)
	}
}
