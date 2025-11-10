package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20250416144635_migration_create_permissions_table",
		Migrate: func(tx *gorm.DB) error {
			// Define your migration logic here
			type permission struct {
				ID    uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
				Name  string    `json:"name" gorm:"type:varchar(100);"`
				Key   string    `json:"key" gorm:"type:varchar(100);"`
				Group string    `json:"group" gorm:"type:varchar(100);"`
			}
			return tx.Migrator().CreateTable(&permission{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("permissions")
		},
	})
}
