package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type OptionTypeReadRepository struct {
	*ReadRepository[model.OptionType]
}

func NewOptionTypeReadRepository(db *gorm.DB) *OptionTypeReadRepository {
	return &OptionTypeReadRepository{ReadRepository: NewReadRepository[model.OptionType](db)}
}

type OptionTypeWriteRepository struct {
	*WriteRepository[model.OptionType]
}

func NewOptionTypeWriteRepository(db *gorm.DB) *OptionTypeWriteRepository {
	return &OptionTypeWriteRepository{WriteRepository: NewWriteRepository[model.OptionType](db)}
}
