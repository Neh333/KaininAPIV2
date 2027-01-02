package refundrequests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/go-chi/chi/v5"
	mssql "github.com/microsoft/go-mssqldb"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/neh333/KaininAPIV2/internal/transport/http/resources"
	"github.com/sirupsen/logrus"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

var (
	errNotFound   = errors.New("order not found")
	errNotPaid    = errors.New("order is not paid")
	errAmount     = errors.New("invalid refund amount")
	errPending    = errors.New("a refund request is already pending")
	errUnresolved = errors.New("refund operation is unresolved")
)

type Request struct {
	RequestID      int64      `json:"requestId" gorm:"column:RequestID;primaryKey;autoIncrement"`
	OrderID        int64      `json:"orderId" gorm:"column:OrderID"`
	CustomerID     int64      `json:"-" gorm:"column:CustomerID"`
	RequestedCents int64      `json:"requestedCents" gorm:"column:RequestedCents"`
	Reason         string     `json:"reason" gorm:"column:Reason"`
	Status         string     `json:"status" gorm:"column:Status"`
	CreatedAt      time.Time  `json:"createdAt" gorm:"column:CreatedAt"`
	ClosedBy       *int64     `json:"-" gorm:"column:ClosedBy"`
	ClosedAt       *time.Time `json:"closedAt,omitempty" gorm:"column:ClosedAt"`
}

func (Request) TableName() string { return "RefundRequests" }

type store interface {
	create(context.Context, int64, int64, int64, string) (Request, error)
	list(context.Context, int64, bool, int) ([]Request, bool, error)
	close(context.Context, int64, int64) (bool, error)
}

type dbStore struct{ db *gorm.DB }

type Controller struct {
	store    store
	identify func(context.Context) (int64, error)
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	h := &Controller{
		store: dbStore{db: db},
		identify: func(ctx context.Context) (int64, error) {
			if session.GetSessionFromRequestContext(ctx) == nil {
				return 0, nil
			}
			return resources.CurrentUserID(ctx, db)
		},
	}
	router.Get("/api/refund-requests", h.listOwn)
	router.Post("/api/refund-requests", h.create)
	admin := router.With(middlewares.RequireOrderStaff(repositories.NewUserReadRepository(db)))
	admin.Get("/api/admin/refund-requests", h.listAdmin)
	admin.Post("/api/admin/refund-requests/{requestID}/close", h.close)
}

func (h *Controller) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	var body struct {
		OrderID        int64  `json:"orderId"`
		RequestedCents int64  `json:"requestedCents"`
		Reason         string `json:"reason"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		http.Error(w, "Invalid refund request", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid refund request", http.StatusBadRequest)
		return
	}
	body.Reason = strings.TrimSpace(body.Reason)
	if body.OrderID <= 0 || body.RequestedCents <= 0 || body.Reason == "" || len(utf16.Encode([]rune(body.Reason))) > 1000 {
		http.Error(w, "Enter an order, amount, and reason of at most 1000 characters", http.StatusBadRequest)
		return
	}
	request, err := h.store.create(r.Context(), userID, body.OrderID, body.RequestedCents, body.Reason)
	switch {
	case errors.Is(err, errNotFound):
		http.Error(w, "Order not found", http.StatusNotFound)
	case errors.Is(err, errNotPaid):
		http.Error(w, "Refund requests require a paid order", http.StatusConflict)
	case errors.Is(err, errAmount):
		http.Error(w, "Requested amount exceeds the order total", http.StatusBadRequest)
	case errors.Is(err, errPending):
		http.Error(w, "A refund request for this order is already pending", http.StatusConflict)
	case err != nil:
		logrus.WithError(err).Error("Failed to create refund request")
		http.Error(w, "Unable to submit your refund request. Contact the store.", http.StatusServiceUnavailable)
	default:
		writeJSON(w, http.StatusCreated, request)
	}
}

func (h *Controller) listOwn(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	h.list(w, r, userID, false)
}

func (h *Controller) signedIn(w http.ResponseWriter, r *http.Request) (int64, bool) {
	userID, err := h.identify(r.Context())
	if err != nil {
		logrus.WithError(err).Error("Failed to identify refund requester")
		http.Error(w, "Unable to load your account", http.StatusInternalServerError)
		return 0, false
	}
	if userID <= 0 {
		http.Error(w, "Sign in to request a refund", http.StatusUnauthorized)
		return 0, false
	}
	return userID, true
}

func (h *Controller) listAdmin(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, 0, true)
}

func (h *Controller) list(w http.ResponseWriter, r *http.Request, userID int64, admin bool) {
	offset := 0
	if value := r.URL.Query().Get("offset"); value != "" {
		var err error
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
	}
	requests, hasMore, err := h.store.list(r.Context(), userID, admin, offset)
	if err != nil {
		logrus.WithError(err).Error("Failed to load refund requests")
		http.Error(w, "Unable to load refund requests", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Requests []Request `json:"requests"`
		HasMore  bool      `json:"hasMore"`
	}{Requests: requests, HasMore: hasMore})
}

func (h *Controller) close(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "requestID"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}
	closed, err := h.store.close(r.Context(), id, userID)
	if errors.Is(err, errUnresolved) {
		http.Error(w, "Refund is still being processed or requires review", http.StatusConflict)
		return
	}
	if err != nil {
		logrus.WithError(err).Error("Failed to close refund request")
		http.Error(w, "Unable to close refund request", http.StatusServiceUnavailable)
		return
	}
	if !closed {
		http.Error(w, "Pending refund request not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s dbStore) create(ctx context.Context, userID, orderID, cents int64, reason string) (Request, error) {
	var order model.Order
	err := s.db.WithContext(ctx).Where("OrderID = ? AND CustomerID = ?", orderID, userID).Take(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Request{}, errNotFound
	}
	if err != nil {
		return Request{}, err
	}
	var status model.OrderStatus
	if err := s.db.WithContext(ctx).Where("OrderStatusID = ?", order.OrderStatusID).Take(&status).Error; err != nil {
		return Request{}, fmt.Errorf("load order status: %w", err)
	}
	if !strings.EqualFold(status.OrderStatusName, "Paid") {
		return Request{}, errNotPaid
	}
	if math.IsNaN(order.Amount) || math.IsInf(order.Amount, 0) || order.Amount <= 0 ||
		float64(cents) > math.Round(order.Amount*100) {
		return Request{}, errAmount
	}
	request := Request{
		OrderID: orderID, CustomerID: userID, RequestedCents: cents,
		Reason: reason, Status: "pending", CreatedAt: time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(&request).Error; err != nil {
		var sqlErr mssql.Error
		if errors.As(err, &sqlErr) && (sqlErr.Number == 2601 || sqlErr.Number == 2627) {
			return Request{}, errPending
		}
		return Request{}, err
	}
	return request, nil
}

func (s dbStore) list(ctx context.Context, userID int64, admin bool, offset int) ([]Request, bool, error) {
	requests := make([]Request, 0)
	query := s.db.WithContext(ctx).Model(&Request{})
	if admin {
		query = query.Where("Status = ?", "pending")
	} else {
		query = query.Where("CustomerID = ?", userID)
	}
	err := query.Order("RequestID DESC").Offset(offset).Limit(26).Find(&requests).Error
	if len(requests) > 25 {
		return requests[:25], true, err
	}
	return requests, false, err
}

func (s dbStore) close(ctx context.Context, requestID, userID int64) (bool, error) {
	result := s.db.WithContext(ctx).Model(&Request{}).
		Where("RequestID = ? AND Status = ?", requestID, "pending").
		Updates(map[string]any{"Status": "closed", "ClosedBy": userID, "ClosedAt": time.Now().UTC()})
	var sqlErr mssql.Error
	if errors.As(result.Error, &sqlErr) && sqlErr.Number == 51001 {
		return false, errUnresolved
	}
	return result.RowsAffected == 1, result.Error
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("Failed to write refund request response")
	}
}
