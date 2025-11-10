package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110140133_migration_alter_user_add_company_id",
		Migrate: func(tx *gorm.DB) error {
			type user struct {
				CompanyID uuid.UUID `json:"company_id" gorm:"type:uuid"`
			}
			return tx.Migrator().AddColumn(&user{}, "CompanyID")
		},
		Rollback: func(tx *gorm.DB) error {
			type user struct {
				CompanyID uuid.UUID `json:"company_id" gorm:"type:uuid"`
			}
			return tx.Migrator().DropColumn(&user{}, "CompanyID")
		},
	})
}
