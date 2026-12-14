package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type ProductReadRepository struct {
	*ReadRepository[model.Product]
}

func NewProductReadRepository(db *gorm.DB) *ProductReadRepository {
	return &ProductReadRepository{ReadRepository: NewReadRepository[model.Product](db)}
}

type ProductWriteRepository struct {
	*WriteRepository[model.Product]
}

func NewProductWriteRepository(db *gorm.DB) *ProductWriteRepository {
	return &ProductWriteRepository{WriteRepository: NewWriteRepository[model.Product](db)}
}
