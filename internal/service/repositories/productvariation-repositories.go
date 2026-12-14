package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type ProductVariationReadRepository struct {
	*ReadRepository[model.ProductVariation]
}

func NewProductVariationReadRepository(db *gorm.DB) *ProductVariationReadRepository {
	return &ProductVariationReadRepository{
		ReadRepository: NewReadRepository[model.ProductVariation](db),
	}
}

type ProductVariationWriteRepository struct {
	*WriteRepository[model.ProductVariation]
}

func NewProductVariationWriteRepository(db *gorm.DB) *ProductVariationWriteRepository {
	return &ProductVariationWriteRepository{
		WriteRepository: NewWriteRepository[model.ProductVariation](db),
	}
}
