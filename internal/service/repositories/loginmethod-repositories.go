package repositories

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type LoginMethodReadRepository struct {
	*ReadRepository[model.LoginMethod]
}

func NewLoginMethodReadRepository(db *gorm.DB) *LoginMethodReadRepository {
	return &LoginMethodReadRepository{ReadRepository: NewReadRepository[model.LoginMethod](db)}
}

func (r *LoginMethodReadRepository) FindBySuperTokensUserID(
	ctx context.Context,
	userID string,
) ([]model.LoginMethod, error) {
	var methods []model.LoginMethod
	err := r.db.WithContext(ctx).
		Where("supertokens_user_id = ?", userID).
		Order("created_at ASC").
		Find(&methods).Error
	return methods, err
}

type LoginMethodWriteRepository struct {
	*WriteRepository[model.LoginMethod]
}

func NewLoginMethodWriteRepository(db *gorm.DB) *LoginMethodWriteRepository {
	return &LoginMethodWriteRepository{WriteRepository: NewWriteRepository[model.LoginMethod](db)}
}
