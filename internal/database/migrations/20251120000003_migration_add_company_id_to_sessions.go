package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251120000003_migration_add_company_id_to_sessions",
		Migrate: func(tx *gorm.DB) error {
			type Session struct {
				CompanyID uuid.UUID `gorm:"type:uuid"`
			}

			return tx.Migrator().AddColumn(&Session{}, "CompanyID")
		},
		Rollback: func(tx *gorm.DB) error {
			type Session struct {
				CompanyID uuid.UUID
			}

			return tx.Migrator().DropColumn(&Session{}, "CompanyID")
		},
	})
}

