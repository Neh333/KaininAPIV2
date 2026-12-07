package bagitems

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeBagItemRequest(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/bagitems/add",
		strings.NewReader(`{"userId":12,"productVariantId":34,"quantity":2,"sessionId":"","isUserBag":true}`),
	)

	decoded, err := decodeBagItemRequest(httptest.NewRecorder(), request)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.UserID == nil || *decoded.UserID != 12 ||
		decoded.ProductVariantID != 34 || decoded.Quantity != 2 || !decoded.IsUserBag {
		t.Fatalf("decoded request = %+v", decoded)
	}
}

func TestDecodeRemoveBagItemByAmountRequest(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/bagitems/remove",
		strings.NewReader(`{"bagId":7,"productVariantId":15,"quantity":2}`),
	)

	decoded, err := decodeRemoveBagItemByAmountRequest(httptest.NewRecorder(), request)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.BagID != 7 || decoded.ProductVariantID != 15 || decoded.Quantity != 2 {
		t.Fatalf("decoded command = %+v", decoded)
	}
}

func TestDecodeRemoveBagItemByAmountRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "unknown field",
			body: `{"bagId":7,"productVariantId":15,"quantity":2,"itemId":4}`,
		},
		{
			name: "trailing JSON",
			body: `{"bagId":7,"productVariantId":15,"quantity":2} {}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodDelete,
				"/api/bagitems/remove",
				strings.NewReader(test.body),
			)
			if _, err := decodeRemoveBagItemByAmountRequest(httptest.NewRecorder(), request); err == nil {
				t.Fatal("expected invalid JSON request to be rejected")
			}
		})
	}
}
