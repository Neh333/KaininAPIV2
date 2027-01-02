package adminrefunds

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/application/refunds"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/neh333/KaininAPIV2/internal/transport/http/resources"
	"github.com/sirupsen/logrus"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"gorm.io/gorm"
)

type processor interface {
	Process(context.Context, int64, int64, int64) (refunds.Operation, error)
}

type Controller struct {
	service  processor
	store    refunds.Store
	identify func(context.Context) (int64, error)
	enabled  bool
}

type response struct {
	RequestID      int64   `json:"requestId"`
	AmountCents    int64   `json:"amountCents"`
	Status         string  `json:"status"`
	SquareRefundID *string `json:"squareRefundId,omitempty"`
}

func RegisterRoutes(router chi.Router, db *gorm.DB, squareClient *squareclient.Client, environment string, enabled bool) {
	store := refunds.DBStore{DB: db}
	h := &Controller{
		service: refunds.Service{Store: store, Provider: refunds.SquareProvider{Client: squareClient}, Environment: environment},
		store:   store, enabled: enabled,
		identify: func(ctx context.Context) (int64, error) { return resources.CurrentUserID(ctx, db) },
	}
	admin := router.With(middlewares.RequireOrderStaff(repositories.NewUserReadRepository(db)))
	admin.Get("/api/admin/refund-requests/{requestID}/refund", h.get)
	admin.Post("/api/admin/refund-requests/{requestID}/refund", h.process)
}

func (h *Controller) get(w http.ResponseWriter, r *http.Request) {
	requestID, ok := parseID(w, r)
	if !ok {
		return
	}
	op, err := h.store.Find(r.Context(), requestID)
	if err != nil {
		logrus.WithError(err).Error("Failed to load refund operation")
		http.Error(w, "Unable to load refund status", http.StatusServiceUnavailable)
		return
	}
	if op == nil {
		http.Error(w, "Refund operation not found", http.StatusNotFound)
		return
	}
	writeOperation(w, *op)
}

func (h *Controller) process(w http.ResponseWriter, r *http.Request) {
	if !h.enabled {
		http.Error(w, "Dashboard refunds are disabled", http.StatusServiceUnavailable)
		return
	}
	requestID, ok := parseID(w, r)
	if !ok {
		return
	}
	var body struct {
		AmountCents int64 `json:"amountCents"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil || body.AmountCents <= 0 {
		http.Error(w, "A positive refund amount is required", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid refund request", http.StatusBadRequest)
		return
	}
	userID, err := h.identify(r.Context())
	if err != nil || userID <= 0 {
		logrus.WithError(err).Error("Failed to identify refund administrator")
		http.Error(w, "Unable to identify administrator", http.StatusInternalServerError)
		return
	}
	op, err := h.service.Process(r.Context(), requestID, userID, body.AmountCents)
	switch {
	case errors.Is(err, refunds.ErrNotFound):
		http.Error(w, "Refund request not found", http.StatusNotFound)
	case errors.Is(err, refunds.ErrConflict):
		http.Error(w, "Refund cannot be processed with this amount or payment. Review the request and Square payment.", http.StatusConflict)
	case errors.Is(err, refunds.ErrReview):
		http.Error(w, "Refund outcome requires manual review in Square. Do not create another refund until it is reconciled.", http.StatusConflict)
	case errors.Is(err, refunds.ErrProvider), errors.Is(err, refunds.ErrInvalidReply):
		logrus.WithError(err).WithField("request_id", requestID).Error("Refund outcome could not be confirmed")
		http.Error(w, "Refund outcome could not be confirmed. Retry this same request or review it in Square; do not create another refund.", http.StatusBadGateway)
	case err != nil:
		logrus.WithError(err).WithField("request_id", requestID).Error("Failed to process refund")
		http.Error(w, "Unable to confirm refund. Review the request before trying again.", http.StatusServiceUnavailable)
	default:
		writeOperation(w, op)
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "requestID"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid refund request ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func writeOperation(w http.ResponseWriter, op refunds.Operation) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(response{
		RequestID: op.RequestID, AmountCents: op.AmountCents, Status: op.Status, SquareRefundID: op.SquareRefundID,
	}); err != nil {
		logrus.WithError(err).Error("Failed to write refund status")
	}
}
