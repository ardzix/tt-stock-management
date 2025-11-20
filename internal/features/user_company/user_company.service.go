package user_company

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"

	"github.com/google/uuid"
)

type UserCompanyService struct {
	repo *UserCompanyRepository
}

func NewUserCompanyService() *UserCompanyService {
	return &UserCompanyService{
		repo: NewUserCompanyRepository(),
	}
}

// GetUserCompanies returns all companies for a user
func (s *UserCompanyService) GetUserCompanies(ctx context.Context, userID uuid.UUID) (*UserCompaniesResponse, error) {
	userCompanies, err := s.repo.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	var companies []CompanyItem
	for _, uc := range userCompanies {
		companies = append(companies, CompanyItem{
			CompanyID:   uc.CompanyID.String(),
			CompanyName: uc.Company.Name,
			RoleID:      uc.RoleID.String(),
			RoleName:    uc.Role.Name,
			IsDefault:   uc.IsDefault,
		})
	}

	return &UserCompaniesResponse{
		Companies: companies,
	}, nil
}

// SwitchCompany switches the active company for a session
func (s *UserCompanyService) SwitchCompany(ctx context.Context, userID, companyID uuid.UUID) error {
	// Check if user has access to the company
	hasAccess, err := s.repo.HasAccess(ctx, userID, companyID)
	if err != nil {
		return err
	}

	if !hasAccess {
		return errors.New("you don't have access to this company")
	}

	// Update default company
	if err := s.repo.SetDefault(ctx, userID, companyID); err != nil {
		helper.Exception(err)
		return errors.New("failed to switch company")
	}

	// Delete all active sessions for this user (force re-login with new company)
	db := config.GetDBConnection()
	if err := db.Table("sessions").Where("user_id = ?", userID).Delete(map[string]interface{}{}).Error; err != nil {
		helper.Exception(err)
	}

	return nil
}

