package refundrequests

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/supertokens/supertokens-golang/recipe/session/sessmodels"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type fakeStore struct {
	userID  int64
	orderID int64
	cents   int64
	reason  string
	err     error
}

func (s *fakeStore) create(_ context.Context, userID, orderID, cents int64, reason string) (Request, error) {
	s.userID, s.orderID, s.cents, s.reason = userID, orderID, cents, reason
	return Request{RequestID: 8, OrderID: orderID, RequestedCents: cents, Reason: reason, Status: "pending"}, s.err
}
func (*fakeStore) list(context.Context, int64, bool, int) ([]Request, bool, error) {
	return []Request{}, false, nil
}
func (*fakeStore) close(context.Context, int64, int64) (bool, error) { return true, nil }

func TestRefundRequestUsesAuthenticatedOwner(t *testing.T) {
	store := &fakeStore{}
	controller := Controller{store: store, identify: func(context.Context) (int64, error) { return 7, nil }}
	response := httptest.NewRecorder()
	body := `{"orderId":12,"requestedCents":1250,"reason":"  Damaged  "}`
	controller.create(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if response.Code != http.StatusCreated || store.userID != 7 || store.orderID != 12 || store.cents != 1250 || store.reason != "Damaged" {
		t.Fatalf("status = %d, store = %+v, body = %s", response.Code, store, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("refund requests must not be cached")
	}
}

func TestRefundRequestRejectsInvalidInput(t *testing.T) {
	for _, body := range []string{
		`{"orderId":1,"requestedCents":0,"reason":"reason"}`,
		`{"orderId":1,"requestedCents":1,"reason":"  "}`,
		`{"orderId":1,"requestedCents":1,"reason":"reason","customerId":8}`,
		`{"orderId":1,"requestedCents":1,"reason":"reason"} {}`,
		`{"orderId":1,"requestedCents":1,"reason":"` + strings.Repeat("😀", 501) + `"}`,
	} {
		store := &fakeStore{}
		controller := Controller{store: store, identify: func(context.Context) (int64, error) { return 7, nil }}
		response := httptest.NewRecorder()
		controller.create(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if response.Code != http.StatusBadRequest || store.userID != 0 {
			t.Fatalf("status = %d, store = %+v", response.Code, store)
		}
	}
}

func TestRefundRequestReportsOwnershipAndDuplicates(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{errNotFound, http.StatusNotFound},
		{errNotPaid, http.StatusConflict},
		{errAmount, http.StatusBadRequest},
		{errPending, http.StatusConflict},
		{errors.New("database unavailable"), http.StatusServiceUnavailable},
	} {
		controller := Controller{
			store:    &fakeStore{err: tc.err},
			identify: func(context.Context) (int64, error) { return 7, nil },
		}
		response := httptest.NewRecorder()
		controller.create(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(
			`{"orderId":1,"requestedCents":1,"reason":"reason"}`)))
		if response.Code != tc.status {
			t.Errorf("%v: got status %d, want %d", tc.err, response.Code, tc.status)
		}
	}
}

func TestRefundRequestRoutesRequireAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/refund-requests"},
		{http.MethodPost, "/api/refund-requests"},
		{http.MethodGet, "/api/admin/refund-requests"},
		{http.MethodPost, "/api/admin/refund-requests/1/close"},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(route.method, route.path, nil))
		if response.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got status %d", route.method, route.path, response.Code)
		}

	}
}

func TestRefundAdminRoutesRejectNonAdmin(t *testing.T) {
	pool := sql.OpenDB(&storeConnector{})
	defer pool.Close()
	db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	RegisterRoutes(router, db)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/refund-requests"},
		{http.MethodPost, "/api/admin/refund-requests/1/close"},
	} {
		request := httptest.NewRequest(route.method, route.path, nil)
		request = request.WithContext(context.WithValue(request.Context(), sessmodels.SessionContext, &sessmodels.TypeSessionContainer{
			GetUserID: func() string { return "shopper" },
		}))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Errorf("%s %s: got status %d, want 403", route.method, route.path, response.Code)
		}
	}
}
