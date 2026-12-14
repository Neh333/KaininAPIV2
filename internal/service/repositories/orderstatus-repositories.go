package repositories

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type OrderStatusReadRepository struct {
	*ReadRepository[model.OrderStatus]
}

func NewOrderStatusReadRepository(db *gorm.DB) *OrderStatusReadRepository {
	return &OrderStatusReadRepository{ReadRepository: NewReadRepository[model.OrderStatus](db)}
}

func (r *OrderStatusReadRepository) FindByName(
	ctx context.Context,
	name string,
) (model.OrderStatus, error) {
	var status model.OrderStatus
	err := r.db.WithContext(ctx).Where("OrderStatusName = ?", name).Take(&status).Error
	return status, err
}

type OrderStatusWriteRepository struct {
	*WriteRepository[model.OrderStatus]
}

func NewOrderStatusWriteRepository(db *gorm.DB) *OrderStatusWriteRepository {
	return &OrderStatusWriteRepository{WriteRepository: NewWriteRepository[model.OrderStatus](db)}
}
