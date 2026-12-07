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
