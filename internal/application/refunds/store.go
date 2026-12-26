package refunds

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type DBStore struct{ DB *gorm.DB }

func (s DBStore) Find(ctx context.Context, requestID int64) (*Operation, error) {
	var operation Operation
	err := s.DB.WithContext(ctx).Where("RequestID = ?", requestID).Take(&operation).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &operation, nil
}

func (s DBStore) Candidate(ctx context.Context, requestID int64) (Candidate, error) {
	return candidateQuery(s.DB.WithContext(ctx), requestID, false)
}

func candidateQuery(db *gorm.DB, requestID int64, lock bool) (Candidate, error) {
	table := "RefundRequests AS r"
	if lock {
		table = "RefundRequests AS r WITH (UPDLOCK, HOLDLOCK)"
	}
	var candidate Candidate
	result := db.Table(table).
		Select("r.RequestID, r.OrderID, r.RequestedCents, r.Status AS RequestStatus, o.Amount AS OrderAmount, COALESCE(o.SquareID, '') AS PaymentID, s.OrderStatusName AS OrderStatus").
		Joins("JOIN Orders AS o ON o.OrderID = r.OrderID").
		Joins("JOIN OrderStatus AS s ON s.OrderStatusID = o.OrderStatusID").
		Where("r.RequestID = ?", requestID).Scan(&candidate)
	if result.Error != nil {
		return Candidate{}, result.Error
	}
	if result.RowsAffected != 1 {
		return Candidate{}, ErrNotFound
	}
	return candidate, nil
}

func (s DBStore) Prepare(ctx context.Context, candidate Candidate, proposed Operation) (Operation, error) {
	var result Operation
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		current, err := candidateQuery(tx, candidate.RequestID, true)
		if err != nil {
			return err
		}
		var existing Operation
		err = tx.Where("RequestID = ?", candidate.RequestID).Take(&existing).Error
		if err == nil {
			result = existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := validateCandidate(current, proposed.AmountCents); err != nil ||
			current.PaymentID != candidate.PaymentID || current.OrderID != candidate.OrderID ||
			current.OrderAmount != candidate.OrderAmount {
			return ErrConflict
		}
		if err := tx.Create(&proposed).Error; err != nil {
			return err
		}
		result = proposed
		return nil
	})
	return result, err
}

func (s DBStore) Record(ctx context.Context, operation Operation, refundID, status string) (Operation, error) {
	result := s.DB.WithContext(ctx).Model(&Operation{}).
		Where("OperationID = ? AND Status IN ? AND (SquareRefundID IS NULL OR SquareRefundID = ?)",
			operation.OperationID, []string{"PREPARED", "PENDING"}, refundID).
		Updates(map[string]any{"SquareRefundID": refundID, "Status": status, "UpdatedAt": time.Now().UTC()})
	if result.Error != nil {
		return Operation{}, result.Error
	}
	current, err := s.Find(ctx, operation.RequestID)
	if err != nil {
		return Operation{}, err
	}
	if current == nil || current.SquareRefundID == nil || *current.SquareRefundID != refundID {
		return Operation{}, fmt.Errorf("refund operation changed while recording Square result")
	}
	return *current, nil
}
