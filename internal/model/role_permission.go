package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RolePermission struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
	RoleID       uuid.UUID `json:"role_id" gorm:"type:uuid"`
	PermissionID uuid.UUID `json:"permission_id" gorm:"type:uuid"`
	CreatedAt    time.Time `json:"created_at"`
}

func (rolePermission *RolePermission) BeforeCreate(_ *gorm.DB) (err error) {
	if rolePermission.ID == uuid.Nil {
		rolePermission.ID = uuid.New()
	}

	return nil
}
