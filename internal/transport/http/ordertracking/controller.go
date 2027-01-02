package ordertracking

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/neh333/KaininAPIV2/internal/transport/http/resources"
	"github.com/sirupsen/logrus"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

type shipmentReader interface {
	GetShipmentWithContext(context.Context, string) (*easypost.Shipment, error)
}

type Controller struct {
	identify func(context.Context) (int64, error)
	shipment func(context.Context, int64, int64, bool) (string, error)
	history  func(context.Context, string) ([]trackingEvent, error)
	provider shipmentReader
}

type trackingResponse struct {
	Status       string `json:"status"`
	TrackingCode string `json:"trackingCode"`
	TrackingURL  string `json:"trackingUrl"`
	Carrier      string `json:"carrier"`
	Service      string `json:"service"`
	LabelURL     string `json:"labelUrl,omitempty"`
}

type trackingEvent struct {
	EventID          string    `json:"eventId" gorm:"column:EventID"`
	Status           string    `json:"status" gorm:"column:Status"`
	Carrier          string    `json:"carrier" gorm:"column:Carrier"`
	TrackerUpdatedAt time.Time `json:"updatedAt" gorm:"column:TrackerUpdatedAt"`
	EventCreatedAt   time.Time `json:"eventCreatedAt" gorm:"column:EventCreatedAt"`
}

func RegisterRoutes(router chi.Router, db *gorm.DB, client *easypost.Client, webhookMode string) {
	webhookMode = strings.ToLower(strings.TrimSpace(webhookMode))
	h := &Controller{
		identify: func(ctx context.Context) (int64, error) {
			if session.GetSessionFromRequestContext(ctx) == nil {
				return 0, nil
			}
			return resources.CurrentUserID(ctx, db)
		},
		shipment: func(ctx context.Context, orderID, userID int64, admin bool) (string, error) {
			var order model.Order
			err := shipmentQuery(db.WithContext(ctx), orderID, userID, admin).Take(&order).Error
			return order.EasyPostShipmentID, err
		},
		history: func(ctx context.Context, shipmentID string) ([]trackingEvent, error) {
			if webhookMode != "test" && webhookMode != "production" {
				return nil, errors.New("EasyPost webhook mode is not configured")
			}
			events := make([]trackingEvent, 0)
			err := db.WithContext(ctx).Table("TrackingEvents").
				Select("EventID, Status, Carrier, TrackerUpdatedAt, EventCreatedAt").
				Where("ShipmentID = ? AND Mode = ?", shipmentID, webhookMode).
				Order("TrackerUpdatedAt DESC").Order("EventCreatedAt DESC").Order("EventID DESC").
				Limit(50).Scan(&events).Error
			return events, err
		},
	}
	if client != nil && strings.TrimSpace(client.APIKey) != "" {
		h.provider = client
	}
	router.Get("/api/orders/{orderID}/tracking", h.own)
	router.Get("/api/orders/{orderID}/tracking/history", h.ownHistory)
	router.With(middlewares.RequireOrderStaff(repositories.NewUserReadRepository(db))).
		Get("/api/admin/orders/{orderID}/tracking", h.admin)
	router.With(middlewares.RequireOrderStaff(repositories.NewUserReadRepository(db))).
		Get("/api/admin/orders/{orderID}/tracking/history", h.adminHistory)
}

func shipmentQuery(db *gorm.DB, orderID, userID int64, admin bool) *gorm.DB {
	query := db.Where("OrderID = ?", orderID)
	if !admin {
		query = query.Where("CustomerID = ?", userID)
	}
	return query
}

func (h *Controller) own(w http.ResponseWriter, r *http.Request) {
	userID, err := h.identify(r.Context())
	if err != nil {
		logrus.WithError(err).Error("Failed to identify tracking requester")
		http.Error(w, "Unable to load your account", http.StatusInternalServerError)
		return
	}
	if userID <= 0 {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	h.get(w, r, userID, false)
}

func (h *Controller) admin(w http.ResponseWriter, r *http.Request) {
	h.get(w, r, 0, true)
}

func (h *Controller) ownHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := h.identify(r.Context())
	if err != nil {
		logrus.WithError(err).Error("Failed to identify tracking requester")
		http.Error(w, "Unable to load your account", http.StatusInternalServerError)
		return
	}
	if userID <= 0 {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	h.getHistory(w, r, userID, false)
}

func (h *Controller) adminHistory(w http.ResponseWriter, r *http.Request) {
	h.getHistory(w, r, 0, true)
}

func (h *Controller) getHistory(w http.ResponseWriter, r *http.Request, userID int64, admin bool) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "orderID"), 10, 64)
	if err != nil || orderID <= 0 {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}
	shipmentID, err := h.shipment(r.Context(), orderID, userID, admin)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && strings.TrimSpace(shipmentID) == "") {
		http.Error(w, "Order shipment not found", http.StatusNotFound)
		return
	}
	if err != nil {
		logrus.WithError(err).Error("Failed to load order shipment")
		http.Error(w, "Unable to load order shipment", http.StatusInternalServerError)
		return
	}
	events, err := h.history(r.Context(), shipmentID)
	if err != nil {
		logrus.WithError(err).Error("Failed to load tracking history")
		http.Error(w, "Tracking history is unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(events); err != nil {
		logrus.WithError(err).Error("Failed to write tracking history")
	}
}

func (h *Controller) get(w http.ResponseWriter, r *http.Request, userID int64, admin bool) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "orderID"), 10, 64)
	if err != nil || orderID <= 0 {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}
	shipmentID, err := h.shipment(r.Context(), orderID, userID, admin)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && strings.TrimSpace(shipmentID) == "") {
		http.Error(w, "Order shipment not found", http.StatusNotFound)
		return
	}
	if err != nil {
		logrus.WithError(err).Error("Failed to load order shipment")
		http.Error(w, "Unable to load order shipment", http.StatusInternalServerError)
		return
	}
	if h.provider == nil {
		http.Error(w, "Tracking is not configured", http.StatusServiceUnavailable)
		return
	}
	shipment, err := h.provider.GetShipmentWithContext(r.Context(), shipmentID)
	if err != nil {
		logrus.WithError(err).Error("Failed to load EasyPost shipment")
		http.Error(w, "Tracking is temporarily unavailable", http.StatusBadGateway)
		return
	}
	if shipment == nil || shipment.ID != shipmentID {
		logrus.WithField("shipment_id", shipmentID).Error("EasyPost returned an unexpected shipment")
		http.Error(w, "Tracking is temporarily unavailable", http.StatusBadGateway)
		return
	}
	result := trackingResponse{
		Status: shipment.Status, TrackingCode: shipment.TrackingCode,
		Carrier: shipment.Carrier, Service: shipment.Service,
	}
	if shipment.Tracker != nil {
		result.Status = shipment.Tracker.Status
		result.TrackingURL = httpsURL(shipment.Tracker.PublicURL)
		if result.TrackingCode == "" {
			result.TrackingCode = shipment.Tracker.TrackingCode
		}
		if result.Carrier == "" {
			result.Carrier = shipment.Tracker.Carrier
		}
	}
	if admin && shipment.PostageLabel != nil {
		result.LabelURL = httpsURL(shipment.PostageLabel.LabelURL)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logrus.WithError(err).Error("Failed to write tracking response")
	}
}

func httpsURL(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	return parsed.String()
}
