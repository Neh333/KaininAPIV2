package easypostwebhook

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const maxBody = 1 << 20

type Event struct {
	EventID          string    `gorm:"column:EventID;primaryKey"`
	Mode             string    `gorm:"column:Mode"`
	ShipmentID       string    `gorm:"column:ShipmentID"`
	TrackerID        string    `gorm:"column:TrackerID"`
	Status           string    `gorm:"column:Status"`
	TrackingCode     string    `gorm:"column:TrackingCode"`
	Carrier          string    `gorm:"column:Carrier"`
	PublicURL        string    `gorm:"column:PublicURL"`
	TrackerUpdatedAt time.Time `gorm:"column:TrackerUpdatedAt"`
	EventCreatedAt   time.Time `gorm:"column:EventCreatedAt"`
	ReceivedAt       time.Time `gorm:"column:ReceivedAt"`
}

func (Event) TableName() string { return "TrackingEvents" }

type Controller struct {
	client *easypost.Client
	secret string
	mode   string
	save   func(context.Context, Event) error
}

func RegisterRoutes(router chi.Router, db *gorm.DB, secret, mode string) {
	h := &Controller{
		client: easypost.New(""), secret: secret, mode: strings.ToLower(strings.TrimSpace(mode)),
		save: func(ctx context.Context, event Event) error {
			err := db.WithContext(ctx).Create(&event).Error
			if duplicateEvent(err) {
				return nil
			}
			return err
		},
	}
	router.Post("/api/easypost/webhook", h.receive)
}

func duplicateEvent(err error) bool {
	var sqlErr interface{ SQLErrorNumber() int32 }
	return errors.As(err, &sqlErr) && (sqlErr.SQLErrorNumber() == 2601 || sqlErr.SQLErrorNumber() == 2627)
}

func (h *Controller) receive(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(h.secret) == "" || (h.mode != "test" && h.mode != "production") {
		http.Error(w, "EasyPost webhook is not configured", http.StatusServiceUnavailable)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		http.Error(w, "Unable to read webhook", http.StatusBadRequest)
		return
	}
	if len(body) > maxBody {
		http.Error(w, "Webhook is too large", http.StatusRequestEntityTooLarge)
		return
	}
	event, err := h.client.ValidateWebhookWithContext(r.Context(), body,
		map[string]interface{}{"X-Hmac-Signature": r.Header.Get("X-Hmac-Signature")}, h.secret)
	if err != nil || event == nil {
		http.Error(w, "Invalid EasyPost webhook", http.StatusForbidden)
		return
	}
	if event.Mode != h.mode {
		http.Error(w, "Unexpected EasyPost webhook environment", http.StatusForbidden)
		return
	}
	if event.Description != "tracker.updated" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	tracker, ok := event.Result.(*easypost.Tracker)
	if !ok || tracker == nil || tracker.Mode != h.mode || event.CreatedAt == nil || tracker.UpdatedAt == nil ||
		!validField(event.ID, 255, true) || !validField(tracker.ID, 255, true) ||
		!validField(tracker.ShipmentID, 255, false) || !validField(tracker.Status, 100, true) ||
		!validField(tracker.TrackingCode, 255, false) || !validField(tracker.Carrier, 100, false) ||
		!validField(tracker.PublicURL, 2048, false) ||
		time.Time(*tracker.UpdatedAt).IsZero() || time.Time(*event.CreatedAt).IsZero() {
		http.Error(w, "Invalid tracking event", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(tracker.ShipmentID) == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	record := Event{
		EventID: event.ID, Mode: h.mode, ShipmentID: tracker.ShipmentID, TrackerID: tracker.ID,
		Status: tracker.Status, TrackingCode: tracker.TrackingCode, Carrier: tracker.Carrier, PublicURL: tracker.PublicURL,
		TrackerUpdatedAt: time.Time(*tracker.UpdatedAt).UTC(), EventCreatedAt: time.Time(*event.CreatedAt).UTC(),
		ReceivedAt: time.Now().UTC(),
	}
	if err := h.save(r.Context(), record); err != nil {
		logrus.WithError(err).Error("Failed to persist EasyPost tracking event")
		http.Error(w, "Unable to record tracking event", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validField(value string, max int, required bool) bool {
	return (!required || strings.TrimSpace(value) != "") && len(utf16.Encode([]rune(value))) <= max
}
