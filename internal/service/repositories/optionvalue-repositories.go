package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type OptionValueReadRepository struct {
	*ReadRepository[model.OptionValue]
}

func NewOptionValueReadRepository(db *gorm.DB) *OptionValueReadRepository {
	return &OptionValueReadRepository{ReadRepository: NewReadRepository[model.OptionValue](db)}
}

type OptionValueWriteRepository struct {
	*WriteRepository[model.OptionValue]
}

func NewOptionValueWriteRepository(db *gorm.DB) *OptionValueWriteRepository {
	return &OptionValueWriteRepository{WriteRepository: NewWriteRepository[model.OptionValue](db)}
}
