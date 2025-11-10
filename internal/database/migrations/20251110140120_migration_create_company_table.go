package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110140120_migration_create_company_table",
		Migrate: func(tx *gorm.DB) error {
			// Define your migration logic here
			type Company struct {
				ID        uuid.UUID      `json:"id" gorm:"type:uuid;primarykey"`
				Name      string         `json:"name" gorm:"type:varchar(100);"`
				CreatedAt time.Time      `json:"created_at"`
				UpdatedAt time.Time      `json:"updated_at"`
				DeletedAt gorm.DeletedAt `json:"deleted_at"`
			}

			return tx.Migrator().CreateTable(&Company{})
		},
		Rollback: func(tx *gorm.DB) error {
			// Define your rollback logic here
			return tx.Migrator().DropTable("companies")
		},
	})
}
