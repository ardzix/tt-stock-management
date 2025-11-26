package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251125120000_migration_add_vehicle_id_to_stock_transactions",
		Migrate: func(tx *gorm.DB) error {
			// Add vehicle_id column to stock_transactions table
			if err := tx.Exec(`
				ALTER TABLE stock_transactions 
				ADD COLUMN IF NOT EXISTS vehicle_id UUID,
				ADD CONSTRAINT fk_stock_transactions_vehicle 
					FOREIGN KEY (vehicle_id) REFERENCES vehicles(id) ON DELETE SET NULL
			`).Error; err != nil {
				return err
			}

			// Add index for vehicle_id
			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_stock_transactions_vehicle_id 
				ON stock_transactions(vehicle_id)
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Remove foreign key constraint
			if err := tx.Exec(`
				ALTER TABLE stock_transactions 
				DROP CONSTRAINT IF EXISTS fk_stock_transactions_vehicle
			`).Error; err != nil {
				return err
			}

			// Drop index
			if err := tx.Exec(`
				DROP INDEX IF EXISTS idx_stock_transactions_vehicle_id
			`).Error; err != nil {
				return err
			}

			// Remove column
			return tx.Exec(`
				ALTER TABLE stock_transactions 
				DROP COLUMN IF EXISTS vehicle_id
			`).Error
		},
	})
}

