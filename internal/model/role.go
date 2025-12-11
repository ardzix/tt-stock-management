package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primarykey"`
	Name        string         `json:"name" gorm:"type:varchar(100);uniqueIndex:idx_role_name_unique"`
	CompanyID   *uuid.UUID     `json:"company_id,omitempty" gorm:"type:uuid;default:NULL"` // Nullable: roles are now global (reference only)
	Permissions []Permission   `gorm:"many2many:role_permissions;joinForeignKey:RoleID;JoinReferences:PermissionID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at"`
}

func (role *Role) BeforeCreate(_ *gorm.DB) (err error) {
	if role.ID == uuid.Nil {
		role.ID = uuid.New()
	}

	return nil
}
