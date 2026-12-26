package create_checkout

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	square "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"github.com/square/square-go-sdk/v5/option"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func TestPaymentOutcomeRequiresReviewUnlessTerminal(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantStatus int
		wantID     string
	}{
		{name: "completed", status: 200, body: `{"payment":{"id":"payment-1","status":"COMPLETED"}}`, wantID: "payment-1"},
		{name: "failed", status: 200, body: `{"payment":{"id":"payment-1","status":"FAILED"}}`, wantStatus: http.StatusPaymentRequired},
		{name: "canceled", status: 200, body: `{"payment":{"id":"payment-1","status":"CANCELED"}}`, wantStatus: http.StatusPaymentRequired},
		{name: "approved", status: 200, body: `{"payment":{"id":"payment-1","status":"APPROVED"}}`, wantStatus: http.StatusBadGateway},
		{name: "missing payment", status: 200, body: `{}`, wantStatus: http.StatusBadGateway},
		{name: "square conflict", status: 409, body: `{"errors":[{"category":"INVALID_REQUEST_ERROR","code":"IDEMPOTENCY_KEY_REUSED"}]}`, wantStatus: http.StatusBadGateway},
		{name: "square bad request", status: 400, body: `{"errors":[{"category":"INVALID_REQUEST_ERROR","code":"BAD_REQUEST"}]}`, wantStatus: http.StatusBadGateway},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/payments") {
					t.Errorf("unexpected provider request: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			db, err := gorm.Open(sqlserver.Open("sqlserver://localhost"), &gorm.Config{
				DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			deps := Dependencies{Square: squareclient.NewClient(option.WithBaseURL(server.URL), option.WithToken("test"))}
			paymentID, err := takePayment(context.Background(), deps, db, 42, &square.CreatePaymentRequest{
				SourceID: "token", IdempotencyKey: "test-key",
				AmountMoney: &square.Money{Amount: square.Int64(100), Currency: square.CurrencyUsd.Ptr()},
			})
			if tt.wantStatus == 0 {
				if err != nil || paymentID != tt.wantID {
					t.Fatalf("payment = %q, err = %v", paymentID, err)
				}
			} else {
				var failure *Failure
				if !errors.As(err, &failure) || failure.StatusCode != tt.wantStatus {
					t.Fatalf("expected status %d, got %v", tt.wantStatus, err)
				}
				if tt.wantStatus == http.StatusBadGateway && !strings.Contains(failure.PublicMessage, "Don't pay again") {
					t.Fatalf("ambiguous response did not warn against retry: %q", failure.PublicMessage)
				}
			}
			if requests != 1 {
				t.Fatalf("got %d provider requests, want one", requests)
			}
		})
	}
}
