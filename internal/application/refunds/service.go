package refunds

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	square "github.com/square/square-go-sdk/v5"
)

var (
	ErrNotFound     = errors.New("refund request not found")
	ErrConflict     = errors.New("refund request cannot be processed")
	ErrReview       = errors.New("refund outcome requires manual review")
	ErrProvider     = errors.New("Square refund is unavailable or unconfirmed")
	ErrInvalidReply = errors.New("Square returned invalid refund details")
)

type Candidate struct {
	RequestID      int64
	OrderID        int64
	RequestedCents int64
	OrderAmount    float64
	RequestStatus  string
	OrderStatus    string
	PaymentID      string
}

type Operation struct {
	OperationID         int64     `gorm:"column:OperationID;primaryKey;autoIncrement"`
	RequestID           int64     `gorm:"column:RequestID"`
	IdempotencyKey      string    `gorm:"column:IdempotencyKey"`
	PaymentID           string    `gorm:"column:PaymentID"`
	PaymentVersionToken string    `gorm:"column:PaymentVersionToken"`
	Environment         string    `gorm:"column:Environment"`
	AmountCents         int64     `gorm:"column:AmountCents"`
	Status              string    `gorm:"column:Status"`
	SquareRefundID      *string   `gorm:"column:SquareRefundID"`
	CreatedBy           int64     `gorm:"column:CreatedBy"`
	CreatedAt           time.Time `gorm:"column:CreatedAt"`
	UpdatedAt           time.Time `gorm:"column:UpdatedAt"`
}

func (Operation) TableName() string { return "RefundOperations" }

type Store interface {
	Find(context.Context, int64) (*Operation, error)
	Candidate(context.Context, int64) (Candidate, error)
	Prepare(context.Context, Candidate, Operation) (Operation, error)
	Record(context.Context, Operation, string, string) (Operation, error)
}

type Provider interface {
	Payment(context.Context, string) (*square.Payment, error)
	Refund(context.Context, *square.RefundPaymentRequest) (*square.PaymentRefund, error)
	GetRefund(context.Context, string) (*square.PaymentRefund, error)
}

type Service struct {
	Store       Store
	Provider    Provider
	Environment string
	Now         func() time.Time
}

// Process retries only the same durable Square request; it never creates a new key for an existing operation.
func (s Service) Process(ctx context.Context, requestID, userID, amount int64) (Operation, error) {
	if requestID <= 0 || userID <= 0 || amount <= 0 || s.Store == nil || s.Provider == nil {
		return Operation{}, ErrConflict
	}
	now := time.Now().UTC()
	if s.Now != nil {
		now = s.Now().UTC()
	}
	op, err := s.Store.Find(ctx, requestID)
	if err != nil {
		return Operation{}, err
	}
	if op == nil {
		candidate, err := s.Store.Candidate(ctx, requestID)
		if err != nil {
			return Operation{}, err
		}
		if err := validateCandidate(candidate, amount); err != nil {
			return Operation{}, err
		}
		payment, err := s.Provider.Payment(ctx, candidate.PaymentID)
		if err != nil {
			return Operation{}, fmt.Errorf("%w: %v", ErrProvider, err)
		}
		if !validPayment(payment, candidate, amount) {
			return Operation{}, ErrConflict
		}
		proposed := Operation{
			RequestID: requestID, IdempotencyKey: uuid.NewString(),
			PaymentID: candidate.PaymentID, PaymentVersionToken: *payment.VersionToken,
			Environment: s.Environment, AmountCents: amount, Status: "PREPARED",
			CreatedBy: userID, CreatedAt: now, UpdatedAt: now,
		}
		prepared, err := s.Store.Prepare(ctx, candidate, proposed)
		if err != nil {
			return Operation{}, err
		}
		op = &prepared
	}
	if op.AmountCents != amount || op.Environment != s.Environment {
		return Operation{}, ErrConflict
	}
	if op.Status == "COMPLETED" || op.Status == "FAILED" || op.Status == "REJECTED" {
		return *op, nil
	}
	var refund *square.PaymentRefund
	if op.SquareRefundID != nil && *op.SquareRefundID != "" {
		refund, err = s.Provider.GetRefund(ctx, *op.SquareRefundID)
	} else {
		if op.Status != "PREPARED" || now.Before(op.CreatedAt) || now.Sub(op.CreatedAt) > 12*time.Hour {
			return *op, ErrReview
		}
		refund, err = s.Provider.Refund(ctx, &square.RefundPaymentRequest{
			IdempotencyKey: op.IdempotencyKey,
			AmountMoney:    &square.Money{Amount: square.Int64(op.AmountCents), Currency: square.CurrencyUsd.Ptr()},
			PaymentID:      square.String(op.PaymentID), PaymentVersionToken: square.String(op.PaymentVersionToken),
			Reason: square.String("Customer refund"),
		})
	}
	if err != nil {
		return *op, fmt.Errorf("%w: %v", ErrProvider, err)
	}
	if !validRefund(refund, *op) {
		return *op, ErrInvalidReply
	}
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.Store.Record(recordCtx, *op, refund.ID, *refund.Status)
}

func validateCandidate(candidate Candidate, amount int64) error {
	if candidate.RequestStatus != "pending" || !strings.EqualFold(candidate.OrderStatus, "Paid") ||
		candidate.PaymentID == "" || candidate.RequestedCents < amount ||
		math.IsNaN(candidate.OrderAmount) || math.IsInf(candidate.OrderAmount, 0) ||
		candidate.OrderAmount <= 0 || float64(amount) > math.Round(candidate.OrderAmount*100) {
		return ErrConflict
	}
	return nil
}

func validPayment(payment *square.Payment, candidate Candidate, amount int64) bool {
	if payment == nil || payment.ID == nil || *payment.ID != candidate.PaymentID ||
		payment.Status == nil || *payment.Status != "COMPLETED" ||
		payment.ReferenceID == nil || *payment.ReferenceID != strconv.FormatInt(candidate.OrderID, 10) ||
		payment.VersionToken == nil || *payment.VersionToken == "" ||
		payment.AmountMoney == nil || payment.AmountMoney.Amount == nil ||
		payment.AmountMoney.Currency == nil || *payment.AmountMoney.Currency != square.CurrencyUsd ||
		float64(*payment.AmountMoney.Amount) != math.Round(candidate.OrderAmount*100) {
		return false
	}
	refunded := int64(0)
	if payment.RefundedMoney != nil {
		if payment.RefundedMoney.Amount == nil || payment.RefundedMoney.Currency == nil ||
			*payment.RefundedMoney.Currency != square.CurrencyUsd {
			return false
		}
		refunded = *payment.RefundedMoney.Amount
	}
	return refunded >= 0 && refunded <= *payment.AmountMoney.Amount && amount <= *payment.AmountMoney.Amount-refunded
}

func validRefund(refund *square.PaymentRefund, op Operation) bool {
	if refund == nil || refund.ID == "" || refund.Status == nil || refund.PaymentID == nil ||
		*refund.PaymentID != op.PaymentID || refund.AmountMoney == nil || refund.AmountMoney.Amount == nil ||
		*refund.AmountMoney.Amount != op.AmountCents || refund.AmountMoney.Currency == nil ||
		*refund.AmountMoney.Currency != square.CurrencyUsd {
		return false
	}
	if op.SquareRefundID != nil && *op.SquareRefundID != "" && *op.SquareRefundID != refund.ID {
		return false
	}
	switch *refund.Status {
	case "PENDING", "COMPLETED", "FAILED", "REJECTED":
		return true
	default:
		return false
	}
}
