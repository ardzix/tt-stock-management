package user_company

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserCompanyRepository struct {
	db *gorm.DB
}

func NewUserCompanyRepository() *UserCompanyRepository {
	return &UserCompanyRepository{
		db: config.GetDBConnection(),
	}
}

// Create creates a new user-company membership
func (r *UserCompanyRepository) Create(ctx context.Context, userCompany *model.UserCompany) error {
	return r.db.WithContext(ctx).Create(userCompany).Error
}

// FindByUserAndCompany finds a user-company membership
func (r *UserCompanyRepository) FindByUserAndCompany(ctx context.Context, userID, companyID uuid.UUID) (*model.UserCompany, error) {
	var uc model.UserCompany
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND company_id = ? AND deleted_at IS NULL", userID, companyID).
		First(&uc).Error
	if err != nil {
		return nil, err
	}
	return &uc, nil
}

// FindByUser gets all companies for a user
func (r *UserCompanyRepository) FindByUser(ctx context.Context, userID uuid.UUID) ([]model.UserCompany, error) {
	var userCompanies []model.UserCompany
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("Role").
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Find(&userCompanies).Error
	return userCompanies, err
}

// FindDefaultByUser gets the default company for a user
func (r *UserCompanyRepository) FindDefaultByUser(ctx context.Context, userID uuid.UUID) (*model.UserCompany, error) {
	var uc model.UserCompany
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_default = ? AND deleted_at IS NULL", userID, true).
		Preload("Role").
		Preload("Company").
		First(&uc).Error
	if err != nil {
		return nil, err
	}
	return &uc, nil
}

// SetDefault sets a company as default for a user
func (r *UserCompanyRepository) SetDefault(ctx context.Context, userID, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Unset all defaults for this user
		if err := tx.Model(&model.UserCompany{}).
			Where("user_id = ?", userID).
			Update("is_default", false).Error; err != nil {
			return err
		}

		// Set the new default
		return tx.Model(&model.UserCompany{}).
			Where("user_id = ? AND company_id = ?", userID, companyID).
			Update("is_default", true).Error
	})
}

// Delete removes a user-company membership
func (r *UserCompanyRepository) Delete(ctx context.Context, userID, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND company_id = ?", userID, companyID).
		Delete(&model.UserCompany{}).Error
}

// HasAccess checks if user has access to a company
func (r *UserCompanyRepository) HasAccess(ctx context.Context, userID, companyID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.UserCompany{}).
		Where("user_id = ? AND company_id = ? AND deleted_at IS NULL", userID, companyID).
		Count(&count).Error
	return count > 0, err
}

