package easypostwebhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EasyPost/easypost-go/v6"
	mssql "github.com/microsoft/go-mssqldb"
)

const webhookBody = `{"id":"evt_1","object":"Event","mode":"test","description":"tracker.updated","created_at":"2026-01-01T10:00:00Z","result":{"id":"trk_1","object":"Tracker","mode":"test","shipment_id":"shp_1","status":"in_transit","tracking_code":"123","carrier":"USPS","updated_at":"2026-01-01T10:01:00Z"}}`

func signature(body string) string {
	mac := hmac.New(sha256.New, []byte("test-secret"))
	_, _ = mac.Write([]byte(body))
	return "hmac-sha256-hex=" + hex.EncodeToString(mac.Sum(nil))
}

func TestWebhookVerifiesSignatureAndStoresTracking(t *testing.T) {
	var records []Event
	controller := &Controller{
		client: easypost.New(""), secret: "test-secret", mode: "test",
		save: func(_ context.Context, event Event) error { records = append(records, event); return nil },
	}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(webhookBody))
	request.Header.Set("X-Hmac-Signature", signature(webhookBody))
	response := httptest.NewRecorder()
	controller.receive(response, request)
	if response.Code != http.StatusNoContent || len(records) != 1 || records[0].ShipmentID != "shp_1" ||
		records[0].Status != "in_transit" || records[0].TrackerID != "trk_1" || records[0].TrackerUpdatedAt.IsZero() {
		t.Fatalf("status=%d records=%+v body=%s", response.Code, records, response.Body.String())
	}
}

func TestWebhookRejectsInvalidSignatureAndMode(t *testing.T) {
	controller := &Controller{
		client: easypost.New(""), secret: "test-secret", mode: "test",
		save: func(context.Context, Event) error { t.Fatal("untrusted webhook was saved"); return nil },
	}
	for _, tt := range []struct {
		body      string
		signature string
		status    int
	}{
		{webhookBody, "wrong", http.StatusForbidden},
		{strings.ReplaceAll(webhookBody, `"mode":"test"`, `"mode":"production"`), signature(strings.ReplaceAll(webhookBody, `"mode":"test"`, `"mode":"production"`)), http.StatusForbidden},
		{strings.Replace(webhookBody, `"id":"evt_1"`, `"id":""`, 1), signature(strings.Replace(webhookBody, `"id":"evt_1"`, `"id":""`, 1)), http.StatusBadRequest},
		{`{invalid`, signature(`{invalid`), http.StatusForbidden},
		{strings.Repeat("x", maxBody+1), "wrong", http.StatusRequestEntityTooLarge},
	} {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
		request.Header.Set("X-Hmac-Signature", tt.signature)
		response := httptest.NewRecorder()
		controller.receive(response, request)
		if response.Code != tt.status {
			t.Errorf("got status %d, want %d", response.Code, tt.status)
		}
	}
}

func TestWebhookRequiresConfiguration(t *testing.T) {
	for _, controller := range []*Controller{
		{client: easypost.New(""), mode: "test"},
		{client: easypost.New(""), secret: "test-secret", mode: "unknown"},
	} {
		response := httptest.NewRecorder()
		controller.receive(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(webhookBody)))
		if response.Code != http.StatusServiceUnavailable {
			t.Fatalf("got status %d, want 503", response.Code)
		}
	}
}

func TestDuplicateEventIsAcknowledged(t *testing.T) {
	for _, tt := range []struct {
		err       error
		duplicate bool
	}{
		{mssql.Error{Number: 2627}, true},
		{&mssql.Error{Number: 2601}, true},
		{mssql.Error{Number: 1205}, false},
		{errors.New("database unavailable"), false},
		{nil, false},
	} {
		if got := duplicateEvent(tt.err); got != tt.duplicate {
			t.Errorf("duplicateEvent(%v) = %v", tt.err, got)
		}
	}
}

func TestWebhookSurfacesStorageFailures(t *testing.T) {
	controller := &Controller{
		client: easypost.New(""), secret: "test-secret", mode: "test",
		save: func(context.Context, Event) error { return errors.New("database unavailable") },
	}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(webhookBody))
	request.Header.Set("X-Hmac-Signature", signature(webhookBody))
	response := httptest.NewRecorder()
	controller.receive(response, request)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want 500", response.Code)
	}
}
