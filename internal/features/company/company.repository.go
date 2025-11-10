package company

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"errors"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CompanyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository() IRepository {
	return &CompanyRepository{
		db: config.GetDBConnection(),
	}
}

func (r *CompanyRepository) GetPaginated(request *dt.Request) (dt.PaginatedResponse[model.Company], error) {
	paginated, err := dt.DataTable(request, r.db, model.Company{})
	if err != nil {
		return paginated, err
	}

	return paginated, nil
}

func (repo *CompanyRepository) FindByName(name string, company *model.Company) error {
	result := repo.db.Where("name = ?", name).First(company)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil
		}
		return result.Error
	}
	return nil
}

func (repo *CompanyRepository) FindById(companyID uuid.UUID, company *model.Company) error {
	err := repo.db.Where("id = ?", companyID).First(company).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *CompanyRepository) Create(tx interface{}, company *model.Company) error {
	db := tx.(*gorm.DB)
	return db.Create(company).Error
}

func (repo *CompanyRepository) Update(modelID uuid.UUID, company *model.Company) error {
	err := repo.db.Where("id = ?", modelID).Clauses(clause.Returning{}).Updates(company).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *CompanyRepository) Delete(modelID uuid.UUID) error {
	result := repo.db.Where("id = ?", modelID).Delete(&model.Company{})
	if result.RowsAffected == 0 {
		return result.Error
	}

	return nil
}
