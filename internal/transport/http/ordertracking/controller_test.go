package ordertracking

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type fakeProvider struct {
	called int
	result *easypost.Shipment
	err    error
}

func (p *fakeProvider) GetShipmentWithContext(_ context.Context, id string) (*easypost.Shipment, error) {
	p.called++
	if id != "shp_1" {
		return nil, errors.New("unexpected shipment")
	}
	return p.result, p.err
}

func TestTrackingRoutesRequireAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil, nil, "test")
	for _, path := range []string{"/api/orders/1/tracking", "/api/admin/orders/1/tracking", "/api/orders/1/tracking/history", "/api/admin/orders/1/tracking/history"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusUnauthorized {
			t.Errorf("%s: got status %d", path, response.Code)
		}
	}
}

func TestTrackingHistoryUsesOrderOwnership(t *testing.T) {
	controller := &Controller{
		identify: func(context.Context) (int64, error) { return 7, nil },
		shipment: func(_ context.Context, orderID, userID int64, admin bool) (string, error) {
			if orderID != 1 || (!admin && userID != 7) {
				return "", gorm.ErrRecordNotFound
			}
			return "shp_1", nil
		},
		history: func(_ context.Context, shipmentID string) ([]trackingEvent, error) {
			if shipmentID != "shp_1" {
				t.Fatal("unexpected shipment")
			}
			return []trackingEvent{{EventID: "evt_1", Status: "in_transit"}}, nil
		},
	}
	router := chi.NewRouter()
	router.Get("/orders/{orderID}", controller.ownHistory)
	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/orders/1", http.StatusOK},
		{"/orders/2", http.StatusNotFound},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if response.Code != tc.status {
			t.Errorf("%s: status=%d body=%s", tc.path, response.Code, response.Body.String())
		}
		if tc.status == http.StatusOK && !strings.Contains(response.Body.String(), "in_transit") {
			t.Errorf("missing saved event: %s", response.Body.String())
		}
	}
}

func TestTrackingHistoryReportsStorageFailure(t *testing.T) {
	controller := &Controller{
		shipment: func(context.Context, int64, int64, bool) (string, error) { return "shp_1", nil },
		history:  func(context.Context, string) ([]trackingEvent, error) { return nil, errors.New("database unavailable") },
	}
	router := chi.NewRouter()
	router.Get("/admin/{orderID}", controller.adminHistory)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/1", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want 503", response.Code)
	}
}

func TestCustomerTrackingQueryIsScopedToOwner(t *testing.T) {
	db, err := gorm.Open(sqlserver.Open("sqlserver://localhost"), &gorm.Config{
		DryRun: true, DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	statement := shipmentQuery(db, 12, 7, false).Take(&model.Order{}).Statement
	if !strings.Contains(statement.SQL.String(), "CustomerID =") || len(statement.Vars) != 2 ||
		statement.Vars[0] != int64(12) || statement.Vars[1] != int64(7) {
		t.Fatalf("customer query = %s, args = %v", statement.SQL.String(), statement.Vars)
	}
}

func TestTrackingProtectsOrdersAndLabels(t *testing.T) {
	provider := &fakeProvider{result: &easypost.Shipment{
		ID: "shp_1", TrackingCode: "track-1",
		Tracker:      &easypost.Tracker{Status: "in_transit", PublicURL: "https://example.test/track"},
		PostageLabel: &easypost.PostageLabel{LabelURL: "https://example.test/label"},
	}}
	controller := &Controller{
		identify: func(context.Context) (int64, error) { return 7, nil },
		shipment: func(_ context.Context, orderID, userID int64, admin bool) (string, error) {
			if orderID != 1 || (!admin && userID != 7) {
				return "", gorm.ErrRecordNotFound
			}
			return "shp_1", nil
		},
		provider: provider,
	}
	router := chi.NewRouter()
	router.Get("/orders/{orderID}", controller.own)
	router.Get("/admin/{orderID}", controller.admin)
	for _, tc := range []struct {
		path      string
		status    int
		wantLabel bool
	}{
		{"/orders/1", http.StatusOK, false},
		{"/admin/1", http.StatusOK, true},
		{"/orders/2", http.StatusNotFound, false},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if response.Code != tc.status || strings.Contains(response.Body.String(), "https://example.test/label") != tc.wantLabel {
			t.Errorf("%s: status=%d body=%s", tc.path, response.Code, response.Body.String())
		}
	}
	if provider.called != 2 {
		t.Fatalf("provider called %d times, want 2", provider.called)
	}
}

func TestTrackingRejectsUntrustedLinksAndWrongShipment(t *testing.T) {
	for _, value := range []string{"http://example.test/label", "javascript:alert(1)", "https://user@example.test/"} {
		if httpsURL(value) != "" {
			t.Errorf("accepted unsafe URL %q", value)
		}
	}
	controller := &Controller{
		shipment: func(context.Context, int64, int64, bool) (string, error) { return "shp_1", nil },
		provider: &fakeProvider{result: &easypost.Shipment{ID: "different"}},
	}
	router := chi.NewRouter()
	router.Get("/admin/{orderID}", controller.admin)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/1", nil))
	if response.Code != http.StatusBadGateway {
		t.Fatalf("got status %d, want 502", response.Code)
	}
}
