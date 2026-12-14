package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type RoleReadRepository struct {
	*ReadRepository[model.Role]
}

func NewRoleReadRepository(db *gorm.DB) *RoleReadRepository {
	return &RoleReadRepository{ReadRepository: NewReadRepository[model.Role](db)}
}

type RoleWriteRepository struct {
	*WriteRepository[model.Role]
}

func NewRoleWriteRepository(db *gorm.DB) *RoleWriteRepository {
	return &RoleWriteRepository{WriteRepository: NewWriteRepository[model.Role](db)}
}
