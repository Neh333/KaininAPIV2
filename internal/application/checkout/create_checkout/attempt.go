package create_checkout

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type paymentAttempt struct {
	AttemptID      int64     `gorm:"column:AttemptID;primaryKey;autoIncrement"`
	OrderID        int64     `gorm:"column:OrderID"`
	CustomerID     int64     `gorm:"column:CustomerID"`
	IdempotencyKey string    `gorm:"column:IdempotencyKey"`
	Environment    string    `gorm:"column:Environment"`
	Status         string    `gorm:"column:Status"`
	PaymentID      *string   `gorm:"column:PaymentID"`
	CreatedAt      time.Time `gorm:"column:CreatedAt"`
	UpdatedAt      time.Time `gorm:"column:UpdatedAt"`
}

func (paymentAttempt) TableName() string { return "CheckoutPaymentAttempts" }

var errExistingAttempt = errors.New("checkout attempt already exists")

func checkAttempts(ctx context.Context, db *gorm.DB, userID int64, key string) error {
	var attempt paymentAttempt
	err := db.WithContext(ctx).
		Where("(CustomerID = ? AND Status = ?) OR IdempotencyKey = ?", userID, "IN_FLIGHT", key).
		Take(&attempt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return errExistingAttempt
}

func recordAttemptFailure(ctx context.Context, db *gorm.DB, attempt paymentAttempt, paymentID string, terminal bool) error {
	values := map[string]any{"UpdatedAt": time.Now().UTC()}
	if paymentID != "" {
		values["PaymentID"] = paymentID
	}
	if terminal {
		values["Status"] = "FAILED"
	}
	result := db.WithContext(ctx).Model(&paymentAttempt{}).
		Where("AttemptID = ? AND Status = ?", attempt.AttemptID, "IN_FLIGHT").Updates(values)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("payment attempt changed while recording its outcome")
	}
	return nil
}

func completeAttempt(ctx context.Context, db *gorm.DB, order model.Order, attempt paymentAttempt, paymentID string, paidStatusID, bagID int64, lines []cartLine) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		update := tx.Model(&model.Order{}).Where("OrderID = ?", order.OrderID).
			Updates(map[string]any{"OrderStatusID": paidStatusID, "SquareID": paymentID})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return errors.New("paid order was not found")
		}
		for _, line := range lines {
			if err := tx.Where("BagID = ? AND ProductVariantID = ? AND Quantity = ?", bagID, line.variantID, line.quantity).
				Delete(&model.BagItem{}).Error; err != nil {
				return fmt.Errorf("clear paid bag item: %w", err)
			}
		}
		update = tx.Model(&paymentAttempt{}).Where("AttemptID = ? AND Status = ?", attempt.AttemptID, "IN_FLIGHT").
			Updates(map[string]any{"Status": "COMPLETED", "PaymentID": paymentID, "UpdatedAt": time.Now().UTC()})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return errors.New("payment attempt changed while confirming its outcome")
		}
		return nil
	})
}
