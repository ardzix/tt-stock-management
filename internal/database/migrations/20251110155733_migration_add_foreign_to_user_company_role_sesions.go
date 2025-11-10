package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110155733_migration_add_foreign_to_user_company_role_sessions",
		Migrate: func(tx *gorm.DB) error {
			type Company struct {
				ID   uuid.UUID `gorm:"type:uuid;primaryKey"`
				Name string
			}

			type Role struct {
				ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
				Name      string
				CompanyID *uuid.UUID
				Company   *Company `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
			}

			type User struct {
				ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
				Name      string
				CompanyID *uuid.UUID
				RoleID    *uuid.UUID

				Company *Company `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
				Role    *Role    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
			}

			type Session struct {
				ID     uuid.UUID `gorm:"type:uuid;primaryKey"`
				Token  string
				UserID uuid.UUID
				User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
			}

			return tx.AutoMigrate(&Company{}, &Role{}, &User{}, &Session{})
		},
		Rollback: func(tx *gorm.DB) error {
			return nil
		},
	})

}
