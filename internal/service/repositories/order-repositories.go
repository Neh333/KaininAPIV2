package repositories

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type OrderReadRepository struct {
	*ReadRepository[model.Order]
}

func NewOrderReadRepository(db *gorm.DB) *OrderReadRepository {
	return &OrderReadRepository{ReadRepository: NewReadRepository[model.Order](db)}
}

func (r *OrderReadRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]model.Order, error) {
	orders := make([]model.Order, 0)
	err := r.db.WithContext(ctx).Where("CustomerID = ?", customerID).Find(&orders).Error
	return orders, err
}

func (r *OrderReadRepository) FindByCustomerIDAndStatusID(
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

func (r *OrderReadRepository) GetByEasyPostShipmentID(
	ctx context.Context,
	easyPostShipmentID string,
) (model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).
		Where("EasyPostShipmentID = ?", easyPostShipmentID).
		Take(&order).Error
	return order, err
}

type OrderWriteRepository struct {
	*WriteRepository[model.Order]
}

func NewOrderWriteRepository(db *gorm.DB) *OrderWriteRepository {
	return &OrderWriteRepository{WriteRepository: NewWriteRepository[model.Order](db)}
}
