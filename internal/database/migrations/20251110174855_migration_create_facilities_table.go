package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Facility struct {
	ID        string `gorm:"type:uuid;primary_key"`
	CompanyID string `gorm:"type:uuid;not null;index:idx_facility_company"`
	Code      string `gorm:"type:varchar(50);not null"`
	Name      string `gorm:"type:varchar(255);not null"`
	Address   string `gorm:"type:text"`
	Status    string `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt string `gorm:"type:timestamptz"`
	UpdatedAt string `gorm:"type:timestamptz"`
	DeletedAt string `gorm:"type:timestamptz;index"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110174855_migration_create_facilities_table",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Facility{}); err != nil {
				return err
			}
			// Add unique constraint for company_id + code
			return tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_facilities_company_code ON facilities(company_id, code) WHERE deleted_at IS NULL").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("facilities")
		},
	})
}
