package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251120000002_migration_create_company_invitations_table",
		Migrate: func(tx *gorm.DB) error {
			type CompanyInvitation struct {
				ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
				CompanyID  uuid.UUID `gorm:"type:uuid;not null;index:idx_invitations_company"`
				Email      string    `gorm:"type:varchar(255);not null;index:idx_invitations_email"`
				RoleID     uuid.UUID `gorm:"type:uuid;not null"`
				Token      string    `gorm:"type:varchar(100);not null;uniqueIndex:idx_invitations_token"`
				Status     string    `gorm:"type:varchar(20);not null;default:'PENDING'"`
				ExpiresAt  time.Time `gorm:"not null"`
				InvitedBy  uuid.UUID `gorm:"type:uuid;not null"`
				AcceptedAt *time.Time
				CreatedAt  time.Time
				UpdatedAt  time.Time
			}

			return tx.Migrator().CreateTable(&CompanyInvitation{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("company_invitations")
		},
	})
}

