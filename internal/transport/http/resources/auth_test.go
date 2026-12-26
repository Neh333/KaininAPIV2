package resources

import (
	"net/http"
	"testing"
)

func TestSquareWebhookIsPublicOnlyForPost(t *testing.T) {
	if !isPublicWebhook(http.MethodPost, "/api/square/webhook") {
		t.Fatal("expected POST Square webhook to bypass session authentication")
	}
	if isPublicWebhook(http.MethodGet, "/api/square/webhook") {
		t.Fatal("expected non-POST Square webhook requests to remain protected")
	}
	if !isPublicWebhook(http.MethodPost, "/api/easypost/webhook") ||
		isPublicWebhook(http.MethodGet, "/api/easypost/webhook") {
		t.Fatal("expected only POST EasyPost webhooks to bypass session authentication")
	}
}

func TestGuestsCanUseBagRoutes(t *testing.T) {
	if !isOptionalSessionRoute(http.MethodGet, "/api/bagitems") ||
		!isOptionalSessionRoute(http.MethodPost, "/api/bagitems/add") {
		t.Fatal("expected bag item routes to allow an optional session")
	}
	if isOptionalSessionRoute(http.MethodGet, "/api/bags") ||
		isOptionalSessionRoute(http.MethodGet, "/api/bag-items") {
		t.Fatal("expected account bag routes to require a session")
	}
}

func TestCheckoutAllowsGuestRequestsWithOptionalSession(t *testing.T) {
	if !isOptionalSessionRoute(http.MethodPost, "/api/checkout") {
		t.Fatal("expected POST checkout to use optional session authentication")
	}
	if isOptionalSessionRoute(http.MethodGet, "/api/checkout") ||
		isOptionalSessionRoute(http.MethodPost, "/api/checkout/cart/guest/cart-id") {
		t.Fatal("expected only POST /api/checkout to allow an optional session")
	}
}
