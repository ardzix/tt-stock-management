package auth

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository() IRepository {
	return &AuthRepository{
		db: config.GetDBConnection(),
	}
}

func (repo *AuthRepository) FindById(userID uuid.UUID, user *model.User, preload bool) error {
	db := repo.db

	if preload {
		db = db.Preload("Role").Preload("Role.Permissions").Preload("Company")
	}

	err := db.Where("id = ?", userID).First(user).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}
func (repo *AuthRepository) Create(tx interface{}, user *model.User) error {
	db := tx.(*gorm.DB)
	return db.Create(user).Error
}

func (repo *AuthRepository) FindByEmail(email string, user *model.User) error {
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

func (repo *AuthRepository) Update(tx interface{}, userID uuid.UUID, user *model.User) error {
	db := tx.(*gorm.DB)
	err := db.Where("id = ?", userID).Clauses(clause.Returning{}).Updates(user).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}
