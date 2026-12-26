package repositories

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type UserReadRepository struct {
	*ReadRepository[model.User]
}

func NewUserReadRepository(db *gorm.DB) *UserReadRepository {
	return &UserReadRepository{ReadRepository: NewReadRepository[model.User](db)}
}

func (r *UserReadRepository) FindBySuperTokensUserID(
	ctx context.Context,
	userID string,
) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("supertokens_user_id = ?", userID).Take(&user).Error
	return user, err
}

type UserWriteRepository struct {
	*WriteRepository[model.User]
}

func NewUserWriteRepository(db *gorm.DB) *UserWriteRepository {
	return &UserWriteRepository{WriteRepository: NewWriteRepository[model.User](db)}
}

// Create leaves an unset role to the database default; zero is not a role.
func (r *UserWriteRepository) Create(ctx context.Context, user *model.User) error {
	query := r.db.WithContext(ctx)
	if user.RoleID == 0 {
		query = query.Omit("RoleID")
	}
	return query.Create(user).Error
}

func (r *UserWriteRepository) SetSquareCustomerProfileID(
	ctx context.Context,
	userID int64,
	profileID string,
) error {
	rowsAffected, err := r.UpdateFieldsScoped(ctx, userID, map[string]any{
		"SquareCustomerProfileID": profileID,
	}, nil)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
