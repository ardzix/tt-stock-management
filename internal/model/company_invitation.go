package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	InvitationStatusPending   = "PENDING"
	InvitationStatusAccepted  = "ACCEPTED"
	InvitationStatusExpired   = "EXPIRED"
	InvitationStatusCancelled = "CANCELLED"
)

type CompanyInvitation struct {
	ID         uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
	CompanyID  uuid.UUID  `json:"company_id" gorm:"type:uuid;not null;index:idx_invitations_company"`
	Email      string     `json:"email" gorm:"type:varchar(255);not null;index:idx_invitations_email"`
	RoleID     uuid.UUID  `json:"role_id" gorm:"type:uuid;not null"`
	Token      string     `json:"token" gorm:"type:varchar(100);not null;uniqueIndex:idx_invitations_token"`
	Status     string     `json:"status" gorm:"type:varchar(20);not null;default:'PENDING'"`
	ExpiresAt  time.Time  `json:"expires_at" gorm:"not null"`
	InvitedBy  uuid.UUID  `json:"invited_by" gorm:"type:uuid;not null"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	// Relations
	Company  *Company `json:"company,omitempty" gorm:"foreignKey:CompanyID;references:ID"`
	Role     *Role    `json:"role,omitempty" gorm:"foreignKey:RoleID;references:ID"`
	Inviter  *User    `json:"inviter,omitempty" gorm:"foreignKey:InvitedBy;references:ID"`
}

func (ci *CompanyInvitation) BeforeCreate(_ *gorm.DB) (err error) {
	if ci.ID == uuid.Nil {
		ci.ID = uuid.New()
	}
	if ci.Token == "" {
		ci.Token = uuid.New().String()
	}
	if ci.Status == "" {
		ci.Status = InvitationStatusPending
	}
	return nil
}

func (CompanyInvitation) TableName() string {
	return "company_invitations"
}

