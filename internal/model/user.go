package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
	Email         string    `json:"email" gorm:"type:varchar(255);"`
	Password      string    `json:"-" gorm:"type:varchar(100);"`
	FirstName     string    `json:"first_name" gorm:"type:varchar(100);"`
	LastName      string    `json:"last_name" gorm:"type:varchar(100);"`
	IsSuperadmin  bool      `json:"is_superadmin" gorm:"type:boolean;default:false"`
	RoleID        uuid.UUID `json:"role_id"`    // Deprecated: will be removed, use UserCompany instead
	CompanyID     uuid.UUID `json:"company_id"` // Deprecated: will be removed, use UserCompany instead

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at"`

	Role    *Role    `json:"role,omitempty" gorm:"foreignKey:RoleID;references:ID"`
	Company *Company `json:"company,omitempty" gorm:"foreignKey:CompanyID;references:ID"`

	// New multi-company relationship
	UserCompanies []UserCompany `json:"user_companies,omitempty" gorm:"foreignKey:UserID"`
}

func (user *User) BeforeCreate(_ *gorm.DB) (err error) {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	return nil
}

// GetCompanyID returns the user's company ID (deprecated, kept for compatibility)
// This will be removed in future versions
func (u *User) GetCompanyID() uuid.UUID {
	return u.CompanyID
}

// GetID returns the user's ID
func (u *User) GetID() uuid.UUID {
	return u.ID
}
