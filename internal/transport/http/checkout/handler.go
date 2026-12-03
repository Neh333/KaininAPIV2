package checkout

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	handler := &Handler{db: db}

	router.Post("/api/checkout", handler.Checkout)
	router.Get("/api/checkout/cart/user/{userID}", handler.GetUserCart)
	router.Get("/api/checkout/cart/guest/{guestCartID}", handler.GetGuestCart)
	router.Post("/api/checkout/addCartItem", handler.AddCartItem)
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) GetGuestCart(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) AddCartItem(w http.ResponseWriter, r *http.Request) {
}
