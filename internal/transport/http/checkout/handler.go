package checkout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const maxCheckoutRequestBody = 64 << 10

type Handler struct {
	bagsRepo              *repositories.BagRepository
	bagItemsRepo          *repositories.BagItemRepository
	ordersRepo            *repositories.OrderRepository
	orderItemsRepo        *repositories.OrderItemRepository
	orderStatusesRepo     *repositories.OrderStatusRepository
	productVariationsRepo *repositories.ProductVariationRepository
	usersRepo             *repositories.UserRepository
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	handler := &Handler{
		bagsRepo:              repositories.NewBagRepository(db),
		bagItemsRepo:          repositories.NewBagItemRepository(db),
		ordersRepo:            repositories.NewOrderRepository(db),
		orderItemsRepo:        repositories.NewOrderItemRepository(db),
		orderStatusesRepo:     repositories.NewOrderStatusRepository(db),
		productVariationsRepo: repositories.NewProductVariationRepository(db),
		usersRepo:             repositories.NewUserRepository(db),
	}

	router.Post("/api/checkout", handler.Checkout)
	router.Get("/api/checkout/cart/user/{userID}", handler.GetUserCart)
	router.Get("/api/checkout/cart/guest/{guestCartID}", handler.GetGuestCart)
	router.Post("/api/checkout/addCartItem", handler.AddCartItem)
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	request, err := decodeCheckoutRequest(w, r)
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			http.Error(w, "Checkout request is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid checkout request", http.StatusBadRequest)
		return
	}

	if err := h.processCheckout(r.Context(), request); err != nil {
		if errors.Is(err, errCheckoutNotImplemented) {
			http.Error(w, err.Error(), http.StatusNotImplemented)
			return
		}
		logrus.WithError(err).Error("Failed to process checkout")
		http.Error(w, "Unable to process checkout", http.StatusInternalServerError)
		return
	}
}

func decodeCheckoutRequest(w http.ResponseWriter, r *http.Request) (CheckoutRequest, error) {
	var request CheckoutRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCheckoutRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return CheckoutRequest{}, fmt.Errorf("decode checkout request: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return CheckoutRequest{}, errors.New("checkout request contains multiple JSON values")
		}
		return CheckoutRequest{}, fmt.Errorf("decode trailing checkout request data: %w", err)
	}
	return request, nil
}

var errCheckoutNotImplemented = errors.New("checkout is not implemented")

func (h *Handler) processCheckout(ctx context.Context, request CheckoutRequest) error {
	return errCheckoutNotImplemented
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "User cart retrieval is not implemented", http.StatusNotImplemented)
}

func (h *Handler) GetGuestCart(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Guest cart retrieval is not implemented", http.StatusNotImplemented)
}

func (h *Handler) AddCartItem(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Adding cart items is not implemented", http.StatusNotImplemented)
}
