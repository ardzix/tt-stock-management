package company_invitation

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyInvitationRepository struct {
	db *gorm.DB
}

func NewCompanyInvitationRepository() *CompanyInvitationRepository {
	return &CompanyInvitationRepository{
		db: config.GetDBConnection(),
	}
}

// Create creates a new invitation
func (r *CompanyInvitationRepository) Create(ctx context.Context, invitation *model.CompanyInvitation) error {
	return r.db.WithContext(ctx).Create(invitation).Error
}

// FindByToken finds an invitation by token
func (r *CompanyInvitationRepository) FindByToken(ctx context.Context, token string) (*model.CompanyInvitation, error) {
	var invitation model.CompanyInvitation
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("Role").
		Where("token = ?", token).
		First(&invitation).Error
	if err != nil {
		return nil, err
	}
	return &invitation, nil
}

// FindPendingByEmail finds pending invitations for an email
func (r *CompanyInvitationRepository) FindPendingByEmail(ctx context.Context, email string) ([]model.CompanyInvitation, error) {
	var invitations []model.CompanyInvitation
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("Role").
		Where("email = ? AND status = ? AND expires_at > ?", email, model.InvitationStatusPending, time.Now()).
		Find(&invitations).Error
	return invitations, err
}

// FindByCompany finds invitations for a company
func (r *CompanyInvitationRepository) FindByCompany(ctx context.Context, companyID uuid.UUID, status string) ([]model.CompanyInvitation, error) {
	var invitations []model.CompanyInvitation
	query := r.db.WithContext(ctx).
		Preload("Role").
		Where("company_id = ?", companyID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("created_at DESC").Find(&invitations).Error
	return invitations, err
}

// UpdateStatus updates invitation status
func (r *CompanyInvitationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if status == model.InvitationStatusAccepted {
		now := time.Now()
		updates["accepted_at"] = &now
	}

	return r.db.WithContext(ctx).
		Model(&model.CompanyInvitation{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// Cancel cancels an invitation
func (r *CompanyInvitationRepository) Cancel(ctx context.Context, id uuid.UUID) error {
	return r.UpdateStatus(ctx, id, model.InvitationStatusCancelled)
}

// ExpireOldInvitations marks expired invitations
func (r *CompanyInvitationRepository) ExpireOldInvitations(ctx context.Context) error {
	return r.db.WithContext(ctx).
		Model(&model.CompanyInvitation{}).
		Where("status = ? AND expires_at < ?", model.InvitationStatusPending, time.Now()).
		Update("status", model.InvitationStatusExpired).Error
}

