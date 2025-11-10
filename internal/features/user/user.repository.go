package user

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

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() IRepository {
	return &UserRepository{
		db: config.GetDBConnection(),
	}
}

func (r *UserRepository) GetPaginated(request *dt.Request) (dt.PaginatedResponse[model.User], error) {
	paginated, err := dt.DataTable(request, r.db, model.User{}, "Role")
	if err != nil {
		return paginated, err
	}

	return paginated, nil
}

func (repo *UserRepository) FindByEmail(email string, user *model.User) error {
	result := repo.db.Where("email = ?", email).First(user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// User not found is not an error in this context
			return nil
		}
		return result.Error
	}
	return nil
}

func (repo *UserRepository) FindById(userID uuid.UUID, user *model.User) error {
	err := repo.db.Where("id = ?", userID).First(user).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *UserRepository) Create(tx interface{}, user *model.User) error {
	db := tx.(*gorm.DB)
	return db.Create(user).Error
}

func (repo *UserRepository) Update(userID uuid.UUID, user *model.User) error {
	err := repo.db.Where("id = ?", userID).Clauses(clause.Returning{}).Updates(user).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *UserRepository) Delete(userID uuid.UUID) error {
	result := repo.db.Where("id = ?", userID).Delete(&model.User{})
	if result.RowsAffected == 0 {
		return result.Error
	}

	return nil
}
