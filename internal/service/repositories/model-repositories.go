package repositories

import (
	"context"
	"database/sql"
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
	db *gorm.DB
}

type BagItemKey struct {
	BagID            int64
	ProductVariantID int64
}

func NewBagItemRepository(db *gorm.DB) *BagItemRepository {
	return &BagItemRepository{db: db}
}

func (r *BagItemRepository) Create(ctx context.Context, item *model.BagItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *BagItemRepository) GetByBagID(ctx context.Context, bagID int64) ([]model.BagItem, error) {
	items := make([]model.BagItem, 0)
	err := r.db.WithContext(ctx).Where("BagID = ?", bagID).Find(&items).Error
	return items, err
}

func (r *BagItemRepository) ListScoped(
	ctx context.Context,
	scope QueryScope,
	limit,
	offset int,
) ([]model.BagItem, error) {
	query := r.db.WithContext(ctx).Model(&model.BagItem{})
	if scope != nil {
		query = scope(query)
	}

	var items []model.BagItem
	err := query.Limit(limit).Offset(offset).Find(&items).Error
	return items, err
}

func (r *BagItemRepository) AddQuantity(ctx context.Context, item *model.BagItem) error {
	return r.db.WithContext(ctx).
		Exec(
			`MERGE [dbo].[BagItems] WITH (HOLDLOCK) AS target
USING (VALUES (?, ?, ?)) AS source ([BagID], [ProductVariantID], [Quantity])
ON target.[BagID] = source.[BagID]
	AND target.[ProductVariantID] = source.[ProductVariantID]
WHEN MATCHED THEN
	UPDATE SET target.[Quantity] = target.[Quantity] + source.[Quantity]
WHEN NOT MATCHED THEN
	INSERT ([BagID], [ProductVariantID], [Quantity])
	VALUES (source.[BagID], source.[ProductVariantID], source.[Quantity]);`,
			item.BagID,
			item.ProductVariantID,
			item.Quantity,
		).Error
}

func (r *BagItemRepository) RemoveQuantity(
	ctx context.Context,
	bagID int64,
	productVariantID int64,
	amount int64,
) (bool, error) {
	found := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var currentQuantity int64
		err := tx.Raw(
			`SELECT [Quantity]
FROM [dbo].[BagItems] WITH (UPDLOCK, ROWLOCK)
WHERE [BagID] = ? AND [ProductVariantID] = ?`,
			bagID,
			productVariantID,
		).Row().Scan(&currentQuantity)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read bag item quantity: %w", err)
		}
		found = true

		if currentQuantity <= amount {
			return tx.Exec(
				"DELETE FROM [dbo].[BagItems] WHERE [BagID] = ? AND [ProductVariantID] = ?",
				bagID,
				productVariantID,
			).Error
		}
		return tx.Exec(
			"UPDATE [dbo].[BagItems] SET [Quantity] = [Quantity] - ? WHERE [BagID] = ? AND [ProductVariantID] = ?",
			amount,
			bagID,
			productVariantID,
		).Error
	})
	if err != nil {
		return false, fmt.Errorf("remove quantity from bag item: %w", err)
	}
	return found, nil
}

func (r *BagItemRepository) GetByIDScoped(ctx context.Context, id any, scope QueryScope) (model.BagItem, error) {
	query, key, err := r.queryByKey(ctx, id, scope)
	if err != nil {
		return model.BagItem{}, err
	}

	var item model.BagItem
	err = query.Where(
		"BagID = ? AND ProductVariantID = ?",
		key.BagID,
		key.ProductVariantID,
	).First(&item).Error
	return item, err
}

func (r *BagItemRepository) UpdateFieldsScoped(
	ctx context.Context,
	id any,
	fields map[string]any,
	scope QueryScope,
) (int, error) {
	query, key, err := r.queryByKey(ctx, id, scope)
	if err != nil {
		return 0, err
	}

	result := query.
		Where("BagID = ? AND ProductVariantID = ?", key.BagID, key.ProductVariantID).
		Updates(fields)
	return int(result.RowsAffected), result.Error
}

func (r *BagItemRepository) DeleteScoped(ctx context.Context, id any, scope QueryScope) (int, error) {
	query, key, err := r.queryByKey(ctx, id, scope)
	if err != nil {
		return 0, err
	}

	result := query.
		Where("BagID = ? AND ProductVariantID = ?", key.BagID, key.ProductVariantID).
		Delete(&model.BagItem{})
	return int(result.RowsAffected), result.Error
}

var _ ResourceRepository[model.BagItem] = (*BagItemRepository)(nil)

func (r *BagItemRepository) queryByKey(
	ctx context.Context,
	id any,
	scope QueryScope,
) (*gorm.DB, BagItemKey, error) {
	key, ok := id.(BagItemKey)
	if !ok {
		return nil, BagItemKey{}, fmt.Errorf("invalid bag item key type %T", id)
	}

	query := r.db.WithContext(ctx).Model(&model.BagItem{})
	if scope != nil {
		query = scope(query)
	}
	return query, key, nil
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

func (r *OrderRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]model.Order, error) {
	orders := make([]model.Order, 0)
	err := r.db.WithContext(ctx).Where("CustomerID = ?", customerID).Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) FindByCustomerIDAndStatusID(
	ctx context.Context,
	customerID int64,
	statusID int64,
) ([]model.Order, error) {
	orders := make([]model.Order, 0)
	err := r.db.WithContext(ctx).
		Where("CustomerID = ? AND OrderStatusID = ?", customerID, statusID).
		Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) GetByEasyPostShipmentID(
	ctx context.Context,
	easyPostShipmentID int64,
) (model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).
		Where("EasyPostShipmentID = ?", easyPostShipmentID).
		Take(&order).Error
	return order, err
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

func (r *OrderStatusRepository) FindByName(ctx context.Context, name string) (model.OrderStatus, error) {
	var status model.OrderStatus
	err := r.db.WithContext(ctx).Where("OrderStatusName = ?", name).Take(&status).Error
	return status, err
}

func NewOrderStatusRepository(db *gorm.DB) *OrderStatusRepository {
	return &OrderStatusRepository{CrudRepository: NewCrudRepository[model.OrderStatus](db)}
}

type ReturnRepository struct {
	*CrudRepository[model.Return]
}

func NewReturnRepository(db *gorm.DB) *ReturnRepository {
	return &ReturnRepository{CrudRepository: NewCrudRepository[model.Return](db)}
}

type ReturnItemRepository struct {
	*CrudRepository[model.ReturnItem]
}

func NewReturnItemRepository(db *gorm.DB) *ReturnItemRepository {
	return &ReturnItemRepository{CrudRepository: NewCrudRepository[model.ReturnItem](db)}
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
