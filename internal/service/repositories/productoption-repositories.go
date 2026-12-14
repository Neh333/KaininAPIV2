package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type ProductOptionReadRepository struct {
	*ReadRepository[model.ProductOption]
}

func NewProductOptionReadRepository(db *gorm.DB) *ProductOptionReadRepository {
	return &ProductOptionReadRepository{ReadRepository: NewReadRepository[model.ProductOption](db)}
}

type ProductOptionWriteRepository struct {
	*WriteRepository[model.ProductOption]
}

func NewProductOptionWriteRepository(db *gorm.DB) *ProductOptionWriteRepository {
	return &ProductOptionWriteRepository{WriteRepository: NewWriteRepository[model.ProductOption](db)}
}
