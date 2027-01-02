package orders

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	orderapp "github.com/neh333/KaininAPIV2/internal/application/orders"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// Orders are created during checkout so this controller only serves order queries.
type Controller struct {
	queries  orderapp.QueryDispatcher
	userRepo *repositories.UserReadRepository
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	orderRepo := repositories.NewOrderReadRepository(db)
	orderStatusRepo := repositories.NewOrderStatusReadRepository(db)
	if err := orderapp.RegisterQueryHandlers(orderRepo, orderStatusRepo); err != nil {
		panic(err)
	}

	controller := &Controller{
		queries:  orderapp.NewGoMediatRDispatcher(),
		userRepo: repositories.NewUserReadRepository(db),
	}

	requireAdmin := middlewares.RequireOrderStaff(controller.userRepo)
	router.With(requireAdmin).Get("/api/admin/orders", controller.GetAllPendingOrders)
	router.Get("/api/orderHistory/{userID}", controller.GetUserOrderHistory)
	router.Get("/api/orders/inTransit/{userID}", controller.GetUserInTransitOrders)
}

func (h *Controller) GetAllPendingOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.queries.GetAllPendingOrders(r.Context())
	if err != nil {
		if errors.Is(err, orderapp.ErrPendingOrderStatus) {
			http.Error(w, "Failed to retrieve pending order status", http.StatusInternalServerError)
			return
		}
		http.Error(w, "Failed to retrieve orders", http.StatusInternalServerError)
		return
	}
	writeOrdersResponse(w, orders)
}

func (h *Controller) GetUserOrderHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseUserID(r)
	if !ok {
		http.Error(w, "Invalid userID", http.StatusBadRequest)
		return
	}

	orders, err := h.queries.GetUserOrderHistory(r.Context(), userID)
	if err != nil {
		http.Error(w, "Failed to retrieve order history", http.StatusInternalServerError)
		return
	}

	writeOrdersResponse(w, orders)
}

func (h *Controller) GetUserInTransitOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := parseUserID(r)
	if !ok {
		http.Error(w, "Invalid userID", http.StatusBadRequest)
		return
	}

	orders, err := h.queries.GetUserInTransitOrders(r.Context(), userID)
	if err != nil {
		if errors.Is(err, orderapp.ErrInTransitStatus) {
			http.Error(w, "Failed to retrieve in-transit order status", http.StatusInternalServerError)
			return
		}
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
