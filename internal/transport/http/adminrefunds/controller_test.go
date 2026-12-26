package adminrefunds

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/application/refunds"
)

type fakeProcessor struct {
	called int
	err    error
}

func (p *fakeProcessor) Process(_ context.Context, requestID, userID, amount int64) (refunds.Operation, error) {
	p.called++
	return refunds.Operation{RequestID: requestID, CreatedBy: userID, AmountCents: amount, Status: "COMPLETED", IdempotencyKey: "secret-key"}, p.err
}

func TestRefundEndpointsRequireAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil, nil, "sandbox", true)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, "/api/admin/refund-requests/1/refund", nil))
		if response.Code != http.StatusUnauthorized {
			t.Errorf("%s: got status %d, want 401", method, response.Code)
		}
	}
}

func TestRefundEndpointGatesAndValidates(t *testing.T) {
	for _, tt := range []struct {
		name    string
		enabled bool
		body    string
		err     error
		status  int
		called  int
	}{
		{name: "disabled", body: `{"amountCents":100}`, status: http.StatusServiceUnavailable},
		{name: "invalid amount", enabled: true, body: `{"amountCents":0}`, status: http.StatusBadRequest},
		{name: "unknown field", enabled: true, body: `{"amountCents":100,"paymentId":"other"}`, status: http.StatusBadRequest},
		{name: "conflict", enabled: true, body: `{"amountCents":100}`, err: refunds.ErrConflict, status: http.StatusConflict, called: 1},
		{name: "unknown", enabled: true, body: `{"amountCents":100}`, err: refunds.ErrProvider, status: http.StatusBadGateway, called: 1},
		{name: "success", enabled: true, body: `{"amountCents":100}`, status: http.StatusOK, called: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			processor := &fakeProcessor{err: tt.err}
			controller := &Controller{
				service: processor, enabled: tt.enabled,
				identify: func(context.Context) (int64, error) { return 7, nil },
			}
			router := chi.NewRouter()
			router.Post("/refund/{requestID}", controller.process)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/refund/1", strings.NewReader(tt.body)))
			if response.Code != tt.status || processor.called != tt.called || strings.Contains(response.Body.String(), "secret-key") {
				t.Fatalf("status=%d calls=%d body=%s", response.Code, processor.called, response.Body.String())
			}
			if tt.err != nil && errors.Is(tt.err, refunds.ErrProvider) && !strings.Contains(response.Body.String(), "do not create another refund") {
				t.Fatalf("unsafe provider failure message: %s", response.Body.String())
			}
		})
	}
}
