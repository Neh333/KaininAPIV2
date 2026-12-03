package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func TestRegisterRoutes(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, &gorm.DB{})

	tests := []struct {
		method string
		path   string
	}{
		{method: http.MethodPost, path: "/api/checkout"},
		{method: http.MethodGet, path: "/api/checkout/cart/user/123"},
		{method: http.MethodGet, path: "/api/checkout/cart/guest/cart-id"},
		{method: http.MethodPost, path: "/api/checkout/addCartItem"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
			}
		})
	}
}
