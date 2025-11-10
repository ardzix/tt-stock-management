package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20250410100555_migration_create_users_table",
		Migrate: func(tx *gorm.DB) error {
			type user struct {
				ID        uuid.UUID      `json:"id" gorm:"type:uuid;primarykey"`
				Email     string         `json:"email" gorm:"type:varchar(255);"`
				Password  string         `json:"-" gorm:"type:varchar(100);"`
				FirstName string         `json:"first_name" gorm:"type:varchar(100);"`
				LastName  string         `json:"last_name" gorm:"type:varchar(100);"`
				CreatedAt time.Time      `json:"created_at"`
				UpdatedAt time.Time      `json:"updated_at"`
				DeletedAt gorm.DeletedAt `json:"deleted_at"`
			}
			return tx.Migrator().CreateTable(&user{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("users")
		},
	})
}
