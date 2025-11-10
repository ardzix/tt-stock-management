package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110140149_migration_alter_role_add_company_id",
		Migrate: func(tx *gorm.DB) error {
			type role struct {
				CompanyID uuid.NullUUID `json:"company_id" gorm:"type:uuid;nullable"`
			}
			return tx.Migrator().AddColumn(&role{}, "CompanyID")
		},
		Rollback: func(tx *gorm.DB) error {
			type role struct {
				CompanyID uuid.NullUUID `json:"company_id" gorm:"type:uuid;nullable"`
			}
			return tx.Migrator().DropColumn(&role{}, "CompanyID")
		},
	})
}
