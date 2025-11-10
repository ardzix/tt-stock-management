package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20250417125735_migration_create_roles_table",
		Migrate: func(tx *gorm.DB) error {
			// Define your migration logic here
			type role struct {
				ID        uuid.UUID      `json:"id" gorm:"type:uuid;primarykey"`
				Name      string         `json:"name" gorm:"type:varchar(100);"`
				CreatedAt time.Time      `json:"created_at"`
				UpdatedAt time.Time      `json:"updated_at"`
				DeletedAt gorm.DeletedAt `json:"deleted_at"`
			}
			return tx.Migrator().CreateTable(&role{})
		},
		Rollback: func(tx *gorm.DB) error {
			// Define your rollback logic here
			return tx.Migrator().DropTable("roles")
		},
	})
}
