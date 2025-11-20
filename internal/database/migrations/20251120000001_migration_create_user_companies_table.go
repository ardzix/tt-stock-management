package database

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251120000001_migration_create_user_companies_table",
		Migrate: func(tx *gorm.DB) error {
			type UserCompany struct {
				ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
				UserID    uuid.UUID `gorm:"type:uuid;not null;index:idx_user_companies_user"`
				CompanyID uuid.UUID `gorm:"type:uuid;not null;index:idx_user_companies_company"`
				RoleID    uuid.UUID `gorm:"type:uuid;not null"`
				IsDefault bool      `gorm:"type:boolean;default:false"`
				CreatedAt time.Time
				UpdatedAt time.Time
				DeletedAt gorm.DeletedAt `gorm:"index"`
			}

			if err := tx.Migrator().CreateTable(&UserCompany{}); err != nil {
				return err
			}

			// Add unique constraint for user_id + company_id
			return tx.Exec(`
				ALTER TABLE user_companies 
				ADD CONSTRAINT uk_user_company UNIQUE (user_id, company_id)
			`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("user_companies")
		},
	})
}

