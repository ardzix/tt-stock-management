package company_invitation

import (
	"StockManagementServer/internal/config"
	userCompanyFeature "StockManagementServer/internal/features/user_company"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyInvitationService struct {
	repo            *CompanyInvitationRepository
	userCompanyRepo *userCompanyFeature.UserCompanyRepository
}

func NewCompanyInvitationService() *CompanyInvitationService {
	return &CompanyInvitationService{
		repo:            NewCompanyInvitationRepository(),
		userCompanyRepo: userCompanyFeature.NewUserCompanyRepository(),
	}
}

// CreateInvitation creates a new company invitation
func (s *CompanyInvitationService) CreateInvitation(ctx context.Context, req *CreateInvitationRequest, inviterID, inviterCompanyID uuid.UUID) (*InvitationResponse, error) {
	// Validate that inviter has access to the company
	hasAccess, err := s.userCompanyRepo.HasAccess(ctx, inviterID, inviterCompanyID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, errors.New("you don't have access to this company")
	}

	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		return nil, errors.New("invalid role ID format")
	}

	// Check if invitation already exists for this email and company
	db := config.GetDBConnection()
	var existingInvitation model.CompanyInvitation
	err = db.Where("email = ? AND company_id = ? AND status = ?", 
		req.Email, inviterCompanyID, model.InvitationStatusPending).
		First(&existingInvitation).Error

	if err == nil {
		return nil, errors.New("invitation already exists for this email")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Create invitation
	invitation := &model.CompanyInvitation{
		CompanyID: inviterCompanyID,
		Email:     req.Email,
		RoleID:    roleID,
		Token:     uuid.New().String(),
		Status:    model.InvitationStatusPending,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7 days
		InvitedBy: inviterID,
	}

	if err := s.repo.Create(ctx, invitation); err != nil {
		helper.Exception(err)
		return nil, errors.New("failed to create invitation")
	}

	// Load relations for response
	db.Preload("Company").Preload("Role").First(invitation, invitation.ID)

	return toInvitationResponse(invitation), nil
}

// GetMyInvitations gets pending invitations for the authenticated user
func (s *CompanyInvitationService) GetMyInvitations(ctx context.Context, email string) (*InvitationsListResponse, error) {
	invitations, err := s.repo.FindPendingByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	var items []InvitationResponse
	for _, inv := range invitations {
		items = append(items, *toInvitationResponse(&inv))
	}

	return &InvitationsListResponse{
		Invitations: items,
	}, nil
}

// GetCompanyInvitations gets all invitations for a company
func (s *CompanyInvitationService) GetCompanyInvitations(ctx context.Context, companyID uuid.UUID, status string) (*InvitationsListResponse, error) {
	invitations, err := s.repo.FindByCompany(ctx, companyID, status)
	if err != nil {
		return nil, err
	}

	var items []InvitationResponse
	for _, inv := range invitations {
		items = append(items, *toInvitationResponse(&inv))
	}

	return &InvitationsListResponse{
		Invitations: items,
	}, nil
}

// AcceptInvitation accepts a company invitation
func (s *CompanyInvitationService) AcceptInvitation(ctx context.Context, token string, userID uuid.UUID) error {
	invitation, err := s.repo.FindByToken(ctx, token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("invitation not found")
		}
		return err
	}

	// Validate invitation
	if invitation.Status != model.InvitationStatusPending {
		return fmt.Errorf("invitation is %s", invitation.Status)
	}

	if time.Now().After(invitation.ExpiresAt) {
		// Update status to expired
		s.repo.UpdateStatus(ctx, invitation.ID, model.InvitationStatusExpired)
		return errors.New("invitation has expired")
	}

	// Check if user already has access to this company
	hasAccess, err := s.userCompanyRepo.HasAccess(ctx, userID, invitation.CompanyID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if hasAccess {
		return errors.New("you already have access to this company")
	}

	// Create user-company membership
	userCompany := &model.UserCompany{
		UserID:    userID,
		CompanyID: invitation.CompanyID,
		RoleID:    invitation.RoleID,
		IsDefault: false, // Not default, user must switch manually
	}

	db := config.GetDBConnection()
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(userCompany).Error; err != nil {
			return err
		}

		// Update invitation status
		if err := s.repo.UpdateStatus(ctx, invitation.ID, model.InvitationStatusAccepted); err != nil {
			return err
		}

		return nil
	})
}

// CancelInvitation cancels a company invitation
func (s *CompanyInvitationService) CancelInvitation(ctx context.Context, invitationID, userID, companyID uuid.UUID) error {
	// Check if user has access to the company
	hasAccess, err := s.userCompanyRepo.HasAccess(ctx, userID, companyID)
	if err != nil {
		return err
	}
	if !hasAccess {
		return errors.New("you don't have access to this company")
	}

	invitation, err := s.repo.FindByToken(ctx, invitationID.String())
	if err != nil {
		return errors.New("invitation not found")
	}

	if invitation.CompanyID != companyID {
		return errors.New("invitation does not belong to your company")
	}

	return s.repo.Cancel(ctx, invitationID)
}

func toInvitationResponse(inv *model.CompanyInvitation) *InvitationResponse {
	resp := &InvitationResponse{
		ID:         inv.ID.String(),
		Email:      inv.Email,
		Token:      inv.Token,
		Status:     inv.Status,
		ExpiresAt:  inv.ExpiresAt.Format(time.RFC3339),
		CreatedAt:  inv.CreatedAt.Format(time.RFC3339),
	}

	if inv.Company != nil {
		resp.CompanyID = inv.Company.ID.String()
		resp.CompanyName = inv.Company.Name
	}

	if inv.Role != nil {
		resp.RoleID = inv.Role.ID.String()
		resp.RoleName = inv.Role.Name
	}

	if inv.AcceptedAt != nil {
		acceptedAt := inv.AcceptedAt.Format(time.RFC3339)
		resp.AcceptedAt = &acceptedAt
	}

	return resp
}

