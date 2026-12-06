package checkout

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"gorm.io/gorm"
)

type Handler struct {
	ordersRepo *repositories.OrderRepository
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	handler := &Handler{
		ordersRepo: repositories.NewOrderRepository(db),
	}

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
