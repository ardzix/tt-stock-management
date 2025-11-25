package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251125101535_migration_add_new_fields_to_tables",
		Migrate: func(tx *gorm.DB) error {
			// 1. Add Description and HighStockThreshold to facility_skus table
			if err := tx.Exec(`
				ALTER TABLE facility_skus 
				ADD COLUMN IF NOT EXISTS description TEXT,
				ADD COLUMN IF NOT EXISTS high_stock_threshold DECIMAL(15,2) DEFAULT 0
			`).Error; err != nil {
				return err
			}

			// 2. Add City and Capacity to facilities table
			if err := tx.Exec(`
				ALTER TABLE facilities 
				ADD COLUMN IF NOT EXISTS city VARCHAR(100),
				ADD COLUMN IF NOT EXISTS capacity DECIMAL(15,2) DEFAULT 0
			`).Error; err != nil {
				return err
			}

			// 3. Add PICName, Address, Email, Logo to companies table
			if err := tx.Exec(`
				ALTER TABLE companies 
				ADD COLUMN IF NOT EXISTS pic_name VARCHAR(255),
				ADD COLUMN IF NOT EXISTS address TEXT,
				ADD COLUMN IF NOT EXISTS email VARCHAR(255),
				ADD COLUMN IF NOT EXISTS logo TEXT
			`).Error; err != nil {
				return err
			}

			// 4. Add Purpose and Endpoint to stock_transactions table
			if err := tx.Exec(`
				ALTER TABLE stock_transactions 
				ADD COLUMN IF NOT EXISTS purpose VARCHAR(50),
				ADD COLUMN IF NOT EXISTS endpoint TEXT
			`).Error; err != nil {
				return err
			}

			// 5. Add IsSuperadmin to users table
			if err := tx.Exec(`
				ALTER TABLE users 
				ADD COLUMN IF NOT EXISTS is_superadmin BOOLEAN DEFAULT FALSE
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Rollback: Remove added columns
			if err := tx.Exec(`
				ALTER TABLE facility_skus 
				DROP COLUMN IF EXISTS description,
				DROP COLUMN IF EXISTS high_stock_threshold
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				ALTER TABLE facilities 
				DROP COLUMN IF EXISTS city,
				DROP COLUMN IF EXISTS capacity
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				ALTER TABLE companies 
				DROP COLUMN IF EXISTS pic_name,
				DROP COLUMN IF EXISTS address,
				DROP COLUMN IF EXISTS email,
				DROP COLUMN IF EXISTS logo
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				ALTER TABLE stock_transactions 
				DROP COLUMN IF EXISTS purpose,
				DROP COLUMN IF EXISTS endpoint
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				ALTER TABLE users 
				DROP COLUMN IF EXISTS is_superadmin
			`).Error; err != nil {
				return err
			}

			return nil
		},
	})
}

