package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20250417132521_migration_create_role_permissions_table",
		Migrate: func(tx *gorm.DB) error {
			// Define your migration logic here
			type rolePermission struct {
				ID           uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
				RoleID       uuid.UUID `json:"role_id" gorm:"type:uuid;"`
				PermissionID uuid.UUID `json:"permission_id" gorm:"type:uuid;"`
				CreatedAt    time.Time `json:"created_at"`
			}
			return tx.Migrator().CreateTable(&rolePermission{})
		},
		Rollback: func(tx *gorm.DB) error {
			// Define your rollback logic here
			return tx.Migrator().DropTable("role_permissions")
		},
	})
}
