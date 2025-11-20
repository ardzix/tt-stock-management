package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type FacilitySKU struct {
	ID                string  `gorm:"type:uuid;primary_key"`
	CompanyID         string  `gorm:"type:uuid;not null;index:idx_facility_sku_company"`
	FacilityID        string  `gorm:"type:uuid;not null;index:idx_facility_sku_facility"`
	SKUID             string  `gorm:"type:uuid;not null;index:idx_facility_sku_sku"`
	LowStockThreshold float64 `gorm:"type:decimal(15,2);default:0"`
	Status            string  `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt         string  `gorm:"type:timestamptz"`
	UpdatedAt         string  `gorm:"type:timestamptz"`
	DeletedAt         string  `gorm:"type:timestamptz;index"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110174856_migration_create_facility_skus_table",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&FacilitySKU{}); err != nil {
				return err
			}
			// Add unique constraint for company_id + facility_id + sk_uid (note: column name in DB is sk_uid, not sku_id)
			return tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_facility_skus_unique ON facility_skus(company_id, facility_id, sk_uid) WHERE deleted_at IS NULL").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("facility_skus")
		},
	})
}
