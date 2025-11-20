package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type StockBalance struct {
	ID         string  `gorm:"type:uuid;primary_key"`
	CompanyID  string  `gorm:"type:uuid;not null;index:idx_stock_balance_company"`
	FacilityID string  `gorm:"type:uuid;not null;index:idx_stock_balance_facility"`
	SKUID      string  `gorm:"type:uuid;not null;index:idx_stock_balance_sku"`
	OnHandQty  float64 `gorm:"type:decimal(15,2);not null;default:0"`
	UpdatedAt  string  `gorm:"type:timestamptz"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110174900_migration_create_stock_balances_table",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&StockBalance{}); err != nil {
				return err
			}
			// Add unique constraint for company_id + facility_id + sk_uid (note: column name in DB is sk_uid, not sku_id)
			return tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_balance_unique ON stock_balances(company_id, facility_id, sk_uid)").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("stock_balances")
		},
	})
}
