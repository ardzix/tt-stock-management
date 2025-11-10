package permission

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository() IRepository {
	return &PermissionRepository{
		db: config.GetDBConnection(),
	}
}

func (repo *PermissionRepository) Create(role []*model.RolePermission) error {
	err := repo.db.Save(role).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *PermissionRepository) Delete(roleID uuid.UUID) error {
	result := repo.db.Where("role_id = ?", roleID).Delete(&model.RolePermission{})
	if result.RowsAffected == 0 {
		return result.Error
	}

	return nil
}

func (r *PermissionRepository) FindAll() ([]model.Permission, error) {
	var permissions []model.Permission
	if err := r.db.Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}
