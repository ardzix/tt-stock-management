package auth

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository() IRepository {
	return &SessionRepository{
		db: config.GetDBConnection(),
	}
}

func (repo *SessionRepository) FindByUserId(userID uuid.UUID, session model.Session) error {
	db := repo.db

	err := db.Where("id = ?", userID).First(&session).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}
func (repo *SessionRepository) FindByToken(token string, session model.Session) error {
	db := repo.db
	err := db.Where("token = ?", token).First(&session).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *SessionRepository) Create(tx interface{}, session model.Session) error {
	db := tx.(*gorm.DB)
	return db.Create(&session).Error
}

func (repo *SessionRepository) Delete(tx interface{}, userID uuid.UUID, session model.Session) error {
	db := tx.(*gorm.DB)
	err := db.Where("id = ?", userID).Clauses(clause.Returning{}).Delete(&session).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}
