package refunds

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	square "github.com/square/square-go-sdk/v5"
)

type memoryStore struct {
	mu        sync.Mutex
	candidate Candidate
	operation *Operation
}

func (s *memoryStore) Find(_ context.Context, _ int64) (*Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.operation == nil {
		return nil, nil
	}
	copy := *s.operation
	return &copy, nil
}
func (s *memoryStore) Candidate(context.Context, int64) (Candidate, error) {
	return s.candidate, nil
}
func (s *memoryStore) Prepare(_ context.Context, _ Candidate, proposed Operation) (Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.operation == nil {
		proposed.OperationID = 1
		s.operation = &proposed
	}
	return *s.operation, nil
}
func (s *memoryStore) Record(_ context.Context, op Operation, id, status string) (Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.operation.Status == "PREPARED" || s.operation.Status == "PENDING" {
		s.operation.Status = status
		s.operation.SquareRefundID = &id
	}
	return *s.operation, nil
}

type fakeProvider struct {
	mu           sync.Mutex
	payment      *square.Payment
	refund       *square.PaymentRefund
	refundError  error
	refundKeys   []string
	paymentCalls int
	getCalls     int
}

func (p *fakeProvider) Payment(context.Context, string) (*square.Payment, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.paymentCalls++
	return p.payment, nil
}
func (p *fakeProvider) Refund(_ context.Context, request *square.RefundPaymentRequest) (*square.PaymentRefund, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.refundKeys = append(p.refundKeys, request.IdempotencyKey)
	return p.refund, p.refundError
}
func (p *fakeProvider) GetRefund(context.Context, string) (*square.PaymentRefund, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.getCalls++
	return p.refund, nil
}

func fixture() (*memoryStore, *fakeProvider, Service, time.Time) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	store := &memoryStore{candidate: Candidate{
		RequestID: 1, OrderID: 12, RequestedCents: 2500, OrderAmount: 25,
		RequestStatus: "pending", OrderStatus: "Paid", PaymentID: "payment",
	}}
	provider := &fakeProvider{
		payment: &square.Payment{
			ID: square.String("payment"), Status: square.String("COMPLETED"), ReferenceID: square.String("12"),
			VersionToken: square.String("version"), AmountMoney: &square.Money{Amount: square.Int64(2500), Currency: square.CurrencyUsd.Ptr()},
		},
		refund: &square.PaymentRefund{
			ID: "refund", Status: square.String("COMPLETED"), PaymentID: square.String("payment"),
			AmountMoney: &square.Money{Amount: square.Int64(1000), Currency: square.CurrencyUsd.Ptr()},
		},
	}
	return store, provider, Service{Store: store, Provider: provider, Environment: "sandbox", Now: func() time.Time { return now }}, now
}

func TestUncertainRefundRetryKeepsOriginalKey(t *testing.T) {
	store, provider, service, _ := fixture()
	provider.refundError = errors.New("connection lost")
	if _, err := service.Process(context.Background(), 1, 5, 1000); !errors.Is(err, ErrProvider) {
		t.Fatalf("got %v, want unknown provider outcome", err)
	}
	provider.refundError = nil
	op, err := service.Process(context.Background(), 1, 5, 1000)
	if err != nil || op.Status != "COMPLETED" || len(provider.refundKeys) != 2 ||
		provider.refundKeys[0] != provider.refundKeys[1] || provider.paymentCalls != 1 ||
		op.IdempotencyKey != store.operation.IdempotencyKey {
		t.Fatalf("operation=%+v keys=%v error=%v", op, provider.refundKeys, err)
	}
}

func TestConcurrentRefundsUseOneDurableOperation(t *testing.T) {
	_, provider, service, _ := fixture()
	var group sync.WaitGroup
	errorsFound := make(chan error, 20)
	for range 20 {
		group.Add(1)
		go func() {
			defer group.Done()
			_, err := service.Process(context.Background(), 1, 5, 1000)
			errorsFound <- err
		}()
	}
	group.Wait()
	close(errorsFound)
	for err := range errorsFound {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range provider.refundKeys {
		if key != provider.refundKeys[0] {
			t.Fatalf("multiple idempotency keys: %v", provider.refundKeys)
		}
	}
}

func TestPendingRefundIsRefreshedNotResubmitted(t *testing.T) {
	_, provider, service, _ := fixture()
	provider.refund.Status = square.String("PENDING")
	if _, err := service.Process(context.Background(), 1, 5, 1000); err != nil {
		t.Fatal(err)
	}
	provider.refund.Status = square.String("COMPLETED")
	op, err := service.Process(context.Background(), 1, 5, 1000)
	if err != nil || op.Status != "COMPLETED" || len(provider.refundKeys) != 1 || provider.getCalls != 1 {
		t.Fatalf("operation=%+v, submissions=%d, refreshes=%d, error=%v", op, len(provider.refundKeys), provider.getCalls, err)
	}
}

func TestRefundRejectsChangedAmountEnvironmentAndExpiredUnknown(t *testing.T) {
	_, provider, service, now := fixture()
	provider.refundError = errors.New("timeout")
	_, _ = service.Process(context.Background(), 1, 5, 1000)
	if _, err := service.Process(context.Background(), 1, 5, 999); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed amount: %v", err)
	}
	service.Environment = "production"
	if _, err := service.Process(context.Background(), 1, 5, 1000); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed environment: %v", err)
	}
	service.Environment = "sandbox"
	service.Now = func() time.Time { return now.Add(13 * time.Hour) }
	if _, err := service.Process(context.Background(), 1, 5, 1000); !errors.Is(err, ErrReview) {
		t.Fatalf("expired unknown outcome: %v", err)
	}
	if len(provider.refundKeys) != 1 {
		t.Fatalf("unexpected refund retry count: %d", len(provider.refundKeys))
	}
}

func TestRefundChecksPaymentIdentityAndRemainingBalance(t *testing.T) {
	for _, mutate := range []func(*square.Payment){
		func(p *square.Payment) { p.ReferenceID = square.String("another-order") },
		func(p *square.Payment) { p.VersionToken = nil },
		func(p *square.Payment) {
			p.RefundedMoney = &square.Money{Amount: square.Int64(2000), Currency: square.CurrencyUsd.Ptr()}
		},
	} {
		store, provider, service, _ := fixture()
		mutate(provider.payment)
		if _, err := service.Process(context.Background(), 1, 5, 1000); !errors.Is(err, ErrConflict) {
			t.Fatalf("got %v, want conflict", err)
		}
		if store.operation != nil || len(provider.refundKeys) != 0 {
			t.Fatal("invalid payment created a refund operation")
		}
	}
}
