package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserCompany struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID      `json:"user_id" gorm:"type:uuid;not null;index:idx_user_companies_user"`
	CompanyID uuid.UUID      `json:"company_id" gorm:"type:uuid;not null;index:idx_user_companies_company"`
	RoleID    uuid.UUID      `json:"role_id" gorm:"type:uuid;not null"`
	IsDefault bool           `json:"is_default" gorm:"type:boolean;default:false"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	User    *User    `json:"user,omitempty" gorm:"foreignKey:UserID;references:ID"`
	Company *Company `json:"company,omitempty" gorm:"foreignKey:CompanyID;references:ID"`
	Role    *Role    `json:"role,omitempty" gorm:"foreignKey:RoleID;references:ID"`
}

func (uc *UserCompany) BeforeCreate(_ *gorm.DB) (err error) {
	if uc.ID == uuid.Nil {
		uc.ID = uuid.New()
	}
	return nil
}

func (UserCompany) TableName() string {
	return "user_companies"
}

