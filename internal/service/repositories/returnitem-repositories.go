package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type ReturnItemReadRepository struct {
	*ReadRepository[model.ReturnItem]
}

func NewReturnItemReadRepository(db *gorm.DB) *ReturnItemReadRepository {
	return &ReturnItemReadRepository{ReadRepository: NewReadRepository[model.ReturnItem](db)}
}

type ReturnItemWriteRepository struct {
	*WriteRepository[model.ReturnItem]
}

func NewReturnItemWriteRepository(db *gorm.DB) *ReturnItemWriteRepository {
	return &ReturnItemWriteRepository{WriteRepository: NewWriteRepository[model.ReturnItem](db)}
}
