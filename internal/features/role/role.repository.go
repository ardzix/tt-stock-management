package role

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"strings"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository() IRepository {
	return &RoleRepository{
		db: config.GetDBConnection(),
	}
}

func (r *RoleRepository) GetPaginated(request *dt.Request) (dt.PaginatedResponse[model.Role], error) {
	// Filter out soft deleted roles
	db := r.db.Where("deleted_at IS NULL")
	paginated, err := dt.DataTable(request, db, model.Role{}, "Permissions")
	if err != nil {
		return paginated, err
	}

	return paginated, nil
}

func (repo *RoleRepository) FindById(id uuid.UUID, role *model.Role) error {
	err := repo.db.Where("id = ? AND deleted_at IS NULL", id).First(role).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *RoleRepository) FindByNameAndCompany(name string, companyID uuid.UUID, role *model.Role) error {
	// Roles are now global, so we just find by name (company_id is ignored)
	query := repo.db.Where("LOWER(name) = ? AND company_id IS NULL AND deleted_at IS NULL", strings.ToLower(name))
	err := query.First(role).Error
	if err != nil {
		helper.Exception(err)
		return err
	}
	return nil
}

// FindByName finds a global role by name
func (repo *RoleRepository) FindByName(name string, role *model.Role) error {
	query := repo.db.Where("LOWER(name) = ? AND company_id IS NULL AND deleted_at IS NULL", strings.ToLower(name))
	err := query.First(role).Error
	if err != nil {
		helper.Exception(err)
		return err
	}
	return nil
}

func (repo *RoleRepository) Create(role *model.Role) error {
	err := repo.db.Save(role).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *RoleRepository) Update(id uuid.UUID, role *model.Role) error {
	err := repo.db.Where("id = ?", id).Clauses(clause.Returning{}).Updates(role).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *RoleRepository) Delete(id uuid.UUID) error {
	result := repo.db.Where("id = ?", id).Delete(&model.Role{})
	if result.RowsAffected == 0 {
		return result.Error
	}

	return nil
}
