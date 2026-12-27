package checkout

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/get_shipping_rates_by_address"
	"gorm.io/gorm"
)

type shippingDispatcher struct {
	err         error
	allow       bool
	recipient   string
	checkoutErr error
}

func (d *shippingDispatcher) CreateCheckout(context.Context, *create_checkout.Command) (create_checkout.Result, error) {
	return create_checkout.Result{}, d.checkoutErr
}

func (d *shippingDispatcher) GetShippingRates(_ context.Context, query *get_shipping_rates_by_address.Query) (get_shipping_rates_by_address.Result, error) {
	d.allow = query.AllowUnverified
	d.recipient = query.RecipientName
	return get_shipping_rates_by_address.Result{}, d.err
}

func TestCheckoutMarksOnlyDefinitiveRejections(t *testing.T) {
	for _, tt := range []struct {
		status  int
		outcome string
	}{
		{http.StatusPaymentRequired, "not-charged"},
		{http.StatusConflict, "not-charged"},
		{http.StatusBadGateway, ""},
		{http.StatusInternalServerError, ""},
	} {
		dispatcher := &shippingDispatcher{checkoutErr: &create_checkout.Failure{
			StatusCode: tt.status, PublicMessage: "test", Err: errors.New("test"),
		}}
		controller := &Controller{dispatcher: dispatcher, identify: func(context.Context) (int64, error) { return 1, nil }}
		response := httptest.NewRecorder()
		controller.Checkout(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`)))
		if response.Code != tt.status || response.Header().Get("X-Checkout-Outcome") != tt.outcome {
			t.Errorf("status %d: got status %d and outcome %q", tt.status, response.Code, response.Header().Get("X-Checkout-Outcome"))
		}
	}
}

func TestCheckoutDoesNotMarkPreviousAttemptAsNotCharged(t *testing.T) {
	dispatcher := &shippingDispatcher{checkoutErr: &create_checkout.Failure{
		StatusCode: http.StatusConflict, PublicMessage: "Review previous payment",
		Err: errors.New("existing attempt"), MayHaveCharged: true,
	}}
	controller := &Controller{dispatcher: dispatcher, identify: func(context.Context) (int64, error) { return 1, nil }}
	response := httptest.NewRecorder()
	controller.Checkout(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`)))
	if response.Code != http.StatusConflict || response.Header().Get("X-Checkout-Outcome") != "" {
		t.Fatalf("status=%d outcome=%q", response.Code, response.Header().Get("X-Checkout-Outcome"))
	}
}

func TestShippingUnverifiedAddressConfirmation(t *testing.T) {
	dispatcher := &shippingDispatcher{err: get_shipping_rates_by_address.ErrAddressUnverified}
	controller := &Controller{
		dispatcher: dispatcher,
		identify:   func(context.Context) (int64, error) { return 1, nil },
		bagID:      func(context.Context, int64) (int64, error) { return 2, nil },
	}
	body := `{"address":{"addressLine1":"1 Example","city":"Example","zipCode":"90001","country":"US"},"recipientName":"Jane Doe","allowUnverified":true}`
	response := httptest.NewRecorder()
	controller.GetShippingRates(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if response.Code != http.StatusUnprocessableEntity || !dispatcher.allow || dispatcher.recipient != "Jane Doe" {
		t.Fatalf("status = %d, allow unverified = %v, recipient = %q", response.Code, dispatcher.allow, dispatcher.recipient)
	}
}

func TestShippingRejectsMissingRecipient(t *testing.T) {
	controller := &Controller{}
	response := httptest.NewRecorder()
	body := `{"address":{"addressLine1":"1 Example","city":"Example","zipCode":"90001","country":"US"}}`
	controller.GetShippingRates(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want 400", response.Code)
	}
}

func TestShippingRatesRejectNonUSDestination(t *testing.T) {
	controller := &Controller{}
	body := `{"address":{"addressLine1":"1 Example","city":"Toronto","zipCode":"M5V 2T6","country":"CA"},"recipientName":"Jane Doe"}`
	response := httptest.NewRecorder()
	controller.GetShippingRates(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "United States") {
		t.Fatalf("status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestShippingReportsMissingConfiguration(t *testing.T) {
	controller := &Controller{
		dispatcher: &shippingDispatcher{err: get_shipping_rates_by_address.ErrShippingNotConfigured},
		identify:   func(context.Context) (int64, error) { return 1, nil },
		bagID:      func(context.Context, int64) (int64, error) { return 2, nil },
	}
	body := `{"address":{"addressLine1":"1 Example","city":"Example","zipCode":"90001","country":"US"},"recipientName":"Jane Doe"}`
	response := httptest.NewRecorder()
	controller.GetShippingRates(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), "not configured") {
		t.Fatalf("status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestRegisterRoutesLeavesUnimplementedRoutesExplicit(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, create_checkout.Dependencies{DB: &gorm.DB{}})

	tests := []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/checkout/cart/user/123"},
		{method: http.MethodGet, path: "/api/checkout/cart/guest/cart-id"},
		{method: http.MethodPost, path: "/api/checkout/addCartItem"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(tt.method, tt.path, nil))

			if response.Code != http.StatusNotImplemented {
				t.Fatalf("expected status %d, got %d", http.StatusNotImplemented, response.Code)
			}
		})
	}
}

func TestGuestsCannotPayOrQuoteShipping(t *testing.T) {
	controller := &Controller{identify: func(context.Context) (int64, error) { return 0, nil }}
	address := `{"addressLine1":"1 Main","city":"Seattle","zipCode":"98101","country":"US"}`

	for name, call := range map[string]struct {
		handler http.HandlerFunc
		body    string
	}{
		"checkout": {controller.Checkout, `{"sourceId":"token"}`},
		"shipping": {controller.GetShippingRates, `{"address":` + address + `,"recipientName":"Jane Doe"}`},
	} {
		t.Run(name, func(t *testing.T) {
			response := httptest.NewRecorder()
			call.handler(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(call.body)))
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestCheckoutRejectsInvalidRequestBodies(t *testing.T) {
	controller := &Controller{}

	tests := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{"sourceId":`},
		{name: "unknown field", body: `{"bag":{"bagId":7}}`},
		{name: "multiple values", body: `{} {}`},
		{name: "oversized body", body: `{"padding":"` + strings.Repeat("x", maxCheckoutRequestBody) + `"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			controller.Checkout(response, httptest.NewRequest(http.MethodPost, "/api/checkout", bytes.NewBufferString(tt.body)))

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
