package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type OrderItemReadRepository struct {
	*ReadRepository[model.OrderItem]
}

func NewOrderItemReadRepository(db *gorm.DB) *OrderItemReadRepository {
	return &OrderItemReadRepository{ReadRepository: NewReadRepository[model.OrderItem](db)}
}

type OrderItemWriteRepository struct {
	*WriteRepository[model.OrderItem]
}

func NewOrderItemWriteRepository(db *gorm.DB) *OrderItemWriteRepository {
	return &OrderItemWriteRepository{WriteRepository: NewWriteRepository[model.OrderItem](db)}
}
