package orders

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const maxBagItemRequestBody = 64 << 10

var (
	errEmptyBagItemRequest       = errors.New("request body is empty")
	errMultipleBagItemJSONValues = errors.New("request body contains multiple JSON values")
)

// DO NOT CERATE ORDERS IN HERE MUST BE IN CHECKOUT TO HANDL SQUARE ORDER CREATIION AN DBINDING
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
	router.Get("/api/orderHistory/{userID}", handler.GetUserOrderHistory)
	router.Get("/api/orders/inTransit/{userID}", handler.GetUserInTransitOrders)
}

func (h *Handler) GetAllPendingOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderRepo.GetAll(r.Context())

	if err != nil {
		http.Error(w, "Failed to retrieve orders", http.StatusInternalServerError)
		return
	}

	pendingOrders := make([]model.Order, 0)
	pendingOrderStatus, err := h.orderStatusRepo.FindByName(r.Context(), "Pending")
	if err != nil {
		http.Error(w, "Failed to retrieve pending order status", http.StatusInternalServerError)
		return
	}
	for _, order := range orders {
		if order.OrderStatusID == pendingOrderStatus.OrderStatusID {
			pendingOrders = append(pendingOrders, order)
		}
	}

	writeOrdersResponse(w, pendingOrders)
}

func (h *Handler) GetUserOrderHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseUserID(r)
	if !ok {
		http.Error(w, "Invalid userID", http.StatusBadRequest)
		return
	}

	orders, err := h.orderRepo.FindByCustomerID(r.Context(), userID)
	if err != nil {
		http.Error(w, "Failed to retrieve order history", http.StatusInternalServerError)
		return
	}

	writeOrdersResponse(w, orders)
}

func (h *Handler) GetUserInTransitOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseUserID(r)
	if !ok {
		http.Error(w, "Invalid userID", http.StatusBadRequest)
		return
	}

	inTransitStatus, err := h.orderStatusRepo.FindByName(r.Context(), "In Transit")
	if err != nil {
		http.Error(w, "Failed to retrieve in-transit order status", http.StatusInternalServerError)
		return
	}

	orders, err := h.orderRepo.FindByCustomerIDAndStatusID(
		r.Context(),
		userID,
		inTransitStatus.OrderStatusID,
	)
	if err != nil {
		http.Error(w, "Failed to retrieve in-transit orders", http.StatusInternalServerError)
		return
	}

	writeOrdersResponse(w, orders)
}

func parseUserID(r *http.Request) (int64, bool) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	return userID, err == nil && userID > 0
}

func writeOrdersResponse(w http.ResponseWriter, orders []model.Order) {
	body, err := json.Marshal(orders)
	if err != nil {
		http.Error(w, "Failed to encode orders", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(body); err != nil {
		logrus.WithError(err).Error("Failed to write orders response")
	}
}
