package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110130844_migration_create_sessions_table",
		Migrate: func(tx *gorm.DB) error {
			// Define your migration logic here
			type Session struct {
				ID        uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;"`
				UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;"`
				Token     string    `json:"token" gorm:"type:text;not null"`
				GrantType string    `json:"grant_type" gorm:"type:text;default:'API';"`
				ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
				CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
			}
			return tx.Migrator().AutoMigrate(&Session{})
		},
		Rollback: func(tx *gorm.DB) error {
			// Define your rollback logic here
			return tx.Migrator().DropTable("sessions")
		},
	})
}
