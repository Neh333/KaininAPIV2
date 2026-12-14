package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type ReturnReadRepository struct {
	*ReadRepository[model.Return]
}

func NewReturnReadRepository(db *gorm.DB) *ReturnReadRepository {
	return &ReturnReadRepository{ReadRepository: NewReadRepository[model.Return](db)}
}

type ReturnWriteRepository struct {
	*WriteRepository[model.Return]
}

func NewReturnWriteRepository(db *gorm.DB) *ReturnWriteRepository {
	return &ReturnWriteRepository{WriteRepository: NewWriteRepository[model.Return](db)}
}
