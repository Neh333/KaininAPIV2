package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type BagReadRepository struct {
	*ReadRepository[model.Bag]
}

func NewBagReadRepository(db *gorm.DB) *BagReadRepository {
	return &BagReadRepository{ReadRepository: NewReadRepository[model.Bag](db)}
}

func (r *BagReadRepository) FindByUserID(ctx context.Context, userID int64) (model.Bag, error) {
	var bag model.Bag
	err := r.db.WithContext(ctx).Where("UserID = ?", userID).Take(&bag).Error
	return bag, err
}

func (r *BagReadRepository) FindBySessionID(ctx context.Context, sessionID string) (model.Bag, error) {
	var bag model.Bag
	err := r.db.WithContext(ctx).Where("SessionID = ?", sessionID).Take(&bag).Error
	return bag, err
}

func (r *BagReadRepository) ExistsForUser(ctx context.Context, userID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Bag{}).Where("UserID = ?", userID).Count(&count).Error
	return count > 0, err
}

func (r *BagReadRepository) ExistsForSession(ctx context.Context, sessionID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Bag{}).Where("SessionID = ?", sessionID).Count(&count).Error
	return count > 0, err
}

type BagWriteRepository struct {
	*WriteRepository[model.Bag]
}

func NewBagWriteRepository(db *gorm.DB) *BagWriteRepository {
	return &BagWriteRepository{WriteRepository: NewWriteRepository[model.Bag](db)}
}

func (r *BagWriteRepository) DeleteExpiredGuestBags(ctx context.Context, cutoff time.Time) (int64, error) {
	var deletedBags int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		expiredBagIDs := tx.Model(&model.Bag{}).
			Select("BagID").
			Where("(UserID = ? OR UserID IS NULL) AND UpdatedAt <= ?", 0, cutoff)

		if err := tx.Where("BagID IN (?)", expiredBagIDs).Delete(&model.BagItem{}).Error; err != nil {
			return fmt.Errorf("delete items from expired guest bags: %w", err)
		}

		result := tx.
			Where("(UserID = ? OR UserID IS NULL) AND UpdatedAt <= ?", 0, cutoff).
			Delete(&model.Bag{})
		if result.Error != nil {
			return fmt.Errorf("delete expired guest bags: %w", result.Error)
		}
		deletedBags = result.RowsAffected
		return nil
	})
	if err != nil {
		return 0, err
	}
	return deletedBags, nil
}
