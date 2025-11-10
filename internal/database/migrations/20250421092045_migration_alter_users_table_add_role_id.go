package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20250421092045_migration_alter_users_table_add_role_id",
		Migrate: func(tx *gorm.DB) error {
			type user struct {
				RoleID uuid.NullUUID `json:"role_id" gorm:"type:uuid;nullable"`
			}
			return tx.Migrator().AddColumn(&user{}, "RoleID")
		},
		Rollback: func(tx *gorm.DB) error {
			type user struct {
				RoleID uuid.NullUUID `json:"role_id" gorm:"type:uuid;nullable"`
			}
			return tx.Migrator().DropColumn(&user{}, "RoleID")
		},
	})
}
