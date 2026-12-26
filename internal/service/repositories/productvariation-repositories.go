package repositories

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

func (r *ProductVariationReadRepository) ListByProductID(ctx context.Context, productID int64) ([]model.ProductVariant, error) {
	variants := make([]model.ProductVariant, 0)
	err := r.db.WithContext(ctx).Raw(
		`SELECT v.ProductVariationID, ISNULL(ot.OptionTypeName, '') AS OptionType,
ISNULL(ov.OptionValueName, '') AS OptionValue, v.Price, v.Available, v.Allocated
FROM ProductVariations v
`+optionJoins+`
WHERE v.ProductID = ?
ORDER BY v.ProductVariationID`,
		productID,
	).Scan(&variants).Error
	return variants, err
}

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
