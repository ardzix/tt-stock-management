package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251126000000_migration_add_vehicle_text_to_stock_transactions",
		Migrate: func(tx *gorm.DB) error {
			// Add vehicle_text column to stock_transactions table
			return tx.Exec(`
				ALTER TABLE stock_transactions 
				ADD COLUMN IF NOT EXISTS vehicle_text VARCHAR(255)
			`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			// Remove column
			return tx.Exec(`
				ALTER TABLE stock_transactions 
				DROP COLUMN IF EXISTS vehicle_text
			`).Error
		},
	})
}

