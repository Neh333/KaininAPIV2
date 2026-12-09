package orders

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"gorm.io/gorm"
)

const maxBagItemRequestBody = 64 << 10

var (
	errEmptyBagItemRequest       = errors.New("request body is empty")
	errMultipleBagItemJSONValues = errors.New("request body contains multiple JSON values")
)

type Handler struct {
	orderRepo       *repositories.OrderRepository
	orderStatusRepo *repositories.OrderStatusRepository
	userRepo        *repositories.UserRepository
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	handler := &Handler{
		orderRepo:       repositories.NewOrderRepository(db),
		orderStatusRepo: repositories.NewOrderStatusRepository(db),
		userRepo:        repositories.NewUserRepository(db),
	}

	requireAdmin := middlewares.RequireAdmin(handler.userRepo)
	router.With(requireAdmin).Get("/api/admin/orders", handler.GetAllPendingOrders)
	router.Get("/api/orderHistory/{UserID}", handler.GetUserOrderHistory)
	router.Get("/api/orders/inTransit/{UserID}", handler.GetUserInTransitOrders)
	router.Post("/api/admin/printShppingLabel", handler.PrintShippingLabel)
}

func (h *Handler) GetAllPendingOrders(w http.ResponseWriter, r *http.Request) {

}
