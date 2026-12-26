package repositories

import (
	"context"
	"errors"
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
	// A session ID must never open a bag that belongs to an account.
	err := r.db.WithContext(ctx).Where("SessionID = ? AND (UserID IS NULL OR UserID = 0)", sessionID).Take(&bag).Error
	return bag, err
}

func (r *BagReadRepository) FindByOwner(ctx context.Context, owner model.BagOwner) (model.Bag, error) {
	if owner.UserID > 0 {
		return r.FindByUserID(ctx, owner.UserID)
	}
	return r.FindBySessionID(ctx, owner.SessionID)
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

// Create stores NULL rather than zero values, so guest bags satisfy the Users foreign key.
func (r *BagWriteRepository) Create(ctx context.Context, bag *model.Bag) error {
	var omit []string
	if bag.UserID == 0 {
		omit = append(omit, "UserID")
	}
	if bag.SessionID == "" {
		omit = append(omit, "SessionID")
	}
	return r.db.WithContext(ctx).Omit(omit...).Create(bag).Error
}

// Touch keeps an active guest bag from expiring.
func (r *BagWriteRepository) Touch(ctx context.Context, bagID int64) error {
	return r.db.WithContext(ctx).Model(&model.Bag{}).
		Where("BagID = ?", bagID).
		Update("UpdatedAt", time.Now().UTC()).Error
}

// ClaimGuestBag moves a guest's cart to the account they signed in to.
func (r *BagWriteRepository) ClaimGuestBag(ctx context.Context, sessionID string, userID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var guest model.Bag
		err := tx.Where("SessionID = ? AND (UserID IS NULL OR UserID = 0)", sessionID).Take(&guest).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find guest bag: %w", err)
		}

		var owned model.Bag
		err = tx.Where("UserID = ?", userID).Take(&owned).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Model(&guest).Updates(map[string]any{
				"UserID": userID, "SessionID": nil, "UpdatedAt": time.Now().UTC(),
			}).Error
		}
		if err != nil {
			return fmt.Errorf("find user bag: %w", err)
		}

		if err := tx.Exec(
			`MERGE [dbo].[BagItems] WITH (HOLDLOCK) AS target
USING (SELECT [ProductVariantID], [Quantity] FROM [dbo].[BagItems] WHERE [BagID] = ?) AS source
ON target.[BagID] = ? AND target.[ProductVariantID] = source.[ProductVariantID]
WHEN MATCHED THEN UPDATE SET target.[Quantity] = target.[Quantity] + source.[Quantity]
WHEN NOT MATCHED THEN INSERT ([BagID], [ProductVariantID], [Quantity])
VALUES (?, source.[ProductVariantID], source.[Quantity]);`,
			guest.BagID, owned.BagID, owned.BagID,
		).Error; err != nil {
			return fmt.Errorf("merge guest bag items: %w", err)
		}
		if err := tx.Where("BagID = ?", guest.BagID).Delete(&model.BagItem{}).Error; err != nil {
			return fmt.Errorf("delete guest bag items: %w", err)
		}
		return tx.Where("BagID = ?", guest.BagID).Delete(&model.Bag{}).Error
	})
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
