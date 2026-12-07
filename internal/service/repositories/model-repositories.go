package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type BagRepository struct {
	*CrudRepository[model.Bag]
}

func NewBagRepository(db *gorm.DB) *BagRepository {
	return &BagRepository{CrudRepository: NewCrudRepository[model.Bag](db)}
}

func (r *BagRepository) FindByUserID(ctx context.Context, userID int64) (model.Bag, error) {
	var bag model.Bag
	err := r.db.WithContext(ctx).Where("UserID = ?", userID).Take(&bag).Error
	return bag, err
}
func (r *BagRepository) FindBySessionID(ctx context.Context, sessionID string) (model.Bag, error) {
	var bag model.Bag
	err := r.db.WithContext(ctx).Where("SessionID = ?", sessionID).Take(&bag).Error
	return bag, err
}

func (r *BagRepository) ExistsForUser(ctx context.Context, userID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Bag{}).Where("UserID = ?", userID).Count(&count).Error
	return count > 0, err
}

func (r *BagRepository) ExistsForSession(ctx context.Context, sessionID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Bag{}).Where("SessionID = ?", sessionID).Count(&count).Error
	return count > 0, err
}

func (r *BagRepository) DeleteExpiredGuestBags(ctx context.Context, cutoff time.Time) (int64, error) {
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

type BagItemRepository struct {
	*CrudRepository[model.BagItem]
}

func NewBagItemRepository(db *gorm.DB) *BagItemRepository {
	return &BagItemRepository{CrudRepository: NewCrudRepository[model.BagItem](db)}
}

type LoginMethodRepository struct {
	*CrudRepository[model.LoginMethod]
}

func NewLoginMethodRepository(db *gorm.DB) *LoginMethodRepository {
	return &LoginMethodRepository{CrudRepository: NewCrudRepository[model.LoginMethod](db)}
}

func (r *LoginMethodRepository) FindBySuperTokensUserID(ctx context.Context, userID string) ([]model.LoginMethod, error) {
	var methods []model.LoginMethod
	err := r.db.WithContext(ctx).
		Where("supertokens_user_id = ?", userID).
		Order("created_at ASC").
		Find(&methods).Error
	return methods, err
}

type NewsletterSubscriptionRepository struct {
	*CrudRepository[model.NewsletterSubscription]
}

func NewNewsletterSubscriptionRepository(db *gorm.DB) *NewsletterSubscriptionRepository {
	return &NewsletterSubscriptionRepository{
		CrudRepository: NewCrudRepository[model.NewsletterSubscription](db),
	}
}

type OptionTypeRepository struct {
	*CrudRepository[model.OptionType]
}

func NewOptionTypeRepository(db *gorm.DB) *OptionTypeRepository {
	return &OptionTypeRepository{CrudRepository: NewCrudRepository[model.OptionType](db)}
}

type OptionValueRepository struct {
	*CrudRepository[model.OptionValue]
}

func NewOptionValueRepository(db *gorm.DB) *OptionValueRepository {
	return &OptionValueRepository{CrudRepository: NewCrudRepository[model.OptionValue](db)}
}

type OrderRepository struct {
	*CrudRepository[model.Order]
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{CrudRepository: NewCrudRepository[model.Order](db)}
}

type OrderItemRepository struct {
	*CrudRepository[model.OrderItem]
}

func NewOrderItemRepository(db *gorm.DB) *OrderItemRepository {
	return &OrderItemRepository{CrudRepository: NewCrudRepository[model.OrderItem](db)}
}

type OrderStatusRepository struct {
	*CrudRepository[model.OrderStatus]
}

func NewOrderStatusRepository(db *gorm.DB) *OrderStatusRepository {
	return &OrderStatusRepository{CrudRepository: NewCrudRepository[model.OrderStatus](db)}
}

type ProductRepository struct {
	*CrudRepository[model.Product]
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{CrudRepository: NewCrudRepository[model.Product](db)}
}

type ProductOptionRepository struct {
	*CrudRepository[model.ProductOption]
}

func NewProductOptionRepository(db *gorm.DB) *ProductOptionRepository {
	return &ProductOptionRepository{CrudRepository: NewCrudRepository[model.ProductOption](db)}
}

type ProductVariationRepository struct {
	*CrudRepository[model.ProductVariation]
}

func NewProductVariationRepository(db *gorm.DB) *ProductVariationRepository {
	return &ProductVariationRepository{CrudRepository: NewCrudRepository[model.ProductVariation](db)}
}

type RoleRepository struct {
	*CrudRepository[model.Role]
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{CrudRepository: NewCrudRepository[model.Role](db)}
}

type UserRepository struct {
	*CrudRepository[model.User]
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{CrudRepository: NewCrudRepository[model.User](db)}
}

func (r *UserRepository) FindBySuperTokensUserID(ctx context.Context, userID string) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("supertokens_user_id = ?", userID).Take(&user).Error
	return user, err
}

func (r *UserRepository) SetSquareCustomerProfileID(ctx context.Context, userID int64, profileID string) error {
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

//thought it was a good idea but oprob should not do this
// type AllRepositories struct {
// 	BagRepository                    *BagRepository
// 	BagItemRepository                *BagItemRepository
// 	LoginMethodRepository            *LoginMethodRepository
// 	NewsletterSubscriptionRepository *NewsletterSubscriptionRepository
// 	OptionTypeRepository             *OptionTypeRepository
// 	OptionValueRepository            *OptionValueRepository
// 	OrderRepository                  *OrderRepository
// 	OrderItemRepository              *OrderItemRepository
// 	OrderStatusRepository            *OrderStatusRepository
// 	ProductRepository                *ProductRepository
// 	ProductOptionRepository          *ProductOptionRepository
// 	ProductVariationRepository       *ProductVariationRepository
// 	RoleRepository                   *RoleRepository
// 	UserRepository                   *UserRepository
// }

// // co
// func NewAllRepositories(db *gorm.DB) *AllRepositories {
// 	return &AllRepositories{
// 		BagRepository:                    NewBagRepository(db),
// 		BagItemRepository:                NewBagItemRepository(db),
// 		LoginMethodRepository:            NewLoginMethodRepository(db),
// 		NewsletterSubscriptionRepository: NewNewsletterSubscriptionRepository(db),
// 		OptionTypeRepository:             NewOptionTypeRepository(db),
// 		OptionValueRepository:            NewOptionValueRepository(db),
// 		OrderRepository:                  NewOrderRepository(db),
// 		OrderItemRepository:              NewOrderItemRepository(db),
// 		OrderStatusRepository:            NewOrderStatusRepository(db),
// 		ProductRepository:                NewProductRepository(db),
// 		ProductOptionRepository:          NewProductOptionRepository(db),
// 		ProductVariationRepository:       NewProductVariationRepository(db),
// 		RoleRepository:                   NewRoleRepository(db),
// 		UserRepository:                   NewUserRepository(db),
// 	}
// }
