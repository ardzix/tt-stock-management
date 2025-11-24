package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251124180000_migration_fix_all_sku_id_constraints",
		Migrate: func(tx *gorm.DB) error {
			// Fix facility_skus table
			// Step 1: Check if column sk_uid exists and rename to sku_id
			var exists bool
			err := tx.Raw(`
				SELECT EXISTS (
					SELECT 1 
					FROM information_schema.columns 
					WHERE table_name = 'facility_skus' 
					AND column_name = 'sk_uid'
				)
			`).Scan(&exists).Error
			if err != nil {
				return err
			}

			if exists {
				// Drop all constraints and indexes that might reference sk_uid
				tx.Exec(`
					DO $$ 
					DECLARE
						r RECORD;
					BEGIN
						-- Drop foreign key constraints
						FOR r IN (
							SELECT conname 
							FROM pg_constraint 
							WHERE conrelid = 'facility_skus'::regclass 
							AND contype = 'f'
							AND (pg_get_constraintdef(oid) LIKE '%sk_uid%' OR pg_get_constraintdef(oid) LIKE '%sku_id%')
						)
						LOOP
							EXECUTE 'ALTER TABLE facility_skus DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
						
						-- Drop indexes
						FOR r IN (
							SELECT indexname 
							FROM pg_indexes 
							WHERE tablename = 'facility_skus' 
							AND (indexdef LIKE '%sk_uid%' OR indexdef LIKE '%sku_id%')
						)
						LOOP
							EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
						END LOOP;
					END $$;
				`)
				
				// Rename column from sk_uid to sku_id
				if err := tx.Exec("ALTER TABLE facility_skus RENAME COLUMN sk_uid TO sku_id").Error; err != nil {
					return err
				}
			}

			// Step 2: Ensure column sku_id exists (if it was never sk_uid)
			var skuIdExists bool
			err = tx.Raw(`
				SELECT EXISTS (
					SELECT 1 
					FROM information_schema.columns 
					WHERE table_name = 'facility_skus' 
					AND column_name = 'sku_id'
				)
			`).Scan(&skuIdExists).Error
			if err != nil {
				return err
			}

			if !skuIdExists {
				// Column doesn't exist, add it
				if err := tx.Exec("ALTER TABLE facility_skus ADD COLUMN sku_id UUID").Error; err != nil {
					return err
				}
				// Copy data from sk_uid if it exists, or set to NULL
				tx.Exec(`
					DO $$
					BEGIN
						IF EXISTS (
							SELECT 1 FROM information_schema.columns 
							WHERE table_name = 'facility_skus' AND column_name = 'sk_uid'
						) THEN
							UPDATE facility_skus SET sku_id = sk_uid WHERE sku_id IS NULL;
						END IF;
					END $$;
				`)
			}

			// Step 3: Recreate indexes and constraints with correct column name
			// Unique index
			tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_facility_skus_unique ON facility_skus(company_id, facility_id, sku_id) WHERE deleted_at IS NULL")
			
			// Regular index if not exists
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_facility_sku_sku ON facility_skus(sku_id)")

			// Fix stock_balances table
			err = tx.Raw(`
				SELECT EXISTS (
					SELECT 1 
					FROM information_schema.columns 
					WHERE table_name = 'stock_balances' 
					AND column_name = 'sk_uid'
				)
			`).Scan(&exists).Error
			if err != nil {
				return err
			}

			if exists {
				// Drop all constraints and indexes
				tx.Exec(`
					DO $$ 
					DECLARE
						r RECORD;
					BEGIN
						-- Drop foreign key constraints
						FOR r IN (
							SELECT conname 
							FROM pg_constraint 
							WHERE conrelid = 'stock_balances'::regclass 
							AND contype = 'f'
							AND (pg_get_constraintdef(oid) LIKE '%sk_uid%' OR pg_get_constraintdef(oid) LIKE '%sku_id%')
						)
						LOOP
							EXECUTE 'ALTER TABLE stock_balances DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
						
						-- Drop indexes
						FOR r IN (
							SELECT indexname 
							FROM pg_indexes 
							WHERE tablename = 'stock_balances' 
							AND (indexdef LIKE '%sk_uid%' OR indexdef LIKE '%sku_id%')
						)
						LOOP
							EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
						END LOOP;
					END $$;
				`)
				
				// Rename column
				if err := tx.Exec("ALTER TABLE stock_balances RENAME COLUMN sk_uid TO sku_id").Error; err != nil {
					return err
				}
			}

			// Ensure sku_id exists in stock_balances
			err = tx.Raw(`
				SELECT EXISTS (
					SELECT 1 
					FROM information_schema.columns 
					WHERE table_name = 'stock_balances' 
					AND column_name = 'sku_id'
				)
			`).Scan(&skuIdExists).Error
			if err != nil {
				return err
			}

			if !skuIdExists {
				if err := tx.Exec("ALTER TABLE stock_balances ADD COLUMN sku_id UUID").Error; err != nil {
					return err
				}
			}

			// Recreate indexes for stock_balances
			tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_balance_unique ON stock_balances(company_id, facility_id, sku_id)")
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_stock_balance_sku ON stock_balances(sku_id)")

			// Fix stock_transaction_lines table if needed
			err = tx.Raw(`
				SELECT EXISTS (
					SELECT 1 
					FROM information_schema.columns 
					WHERE table_name = 'stock_transaction_lines' 
					AND column_name = 'sk_uid'
				)
			`).Scan(&exists).Error
			if err != nil {
				return err
			}

			if exists {
				// Drop constraints and indexes
				tx.Exec(`
					DO $$ 
					DECLARE
						r RECORD;
					BEGIN
						FOR r IN (
							SELECT conname 
							FROM pg_constraint 
							WHERE conrelid = 'stock_transaction_lines'::regclass 
							AND contype = 'f'
							AND (pg_get_constraintdef(oid) LIKE '%sk_uid%' OR pg_get_constraintdef(oid) LIKE '%sku_id%')
						)
						LOOP
							EXECUTE 'ALTER TABLE stock_transaction_lines DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
						
						FOR r IN (
							SELECT indexname 
							FROM pg_indexes 
							WHERE tablename = 'stock_transaction_lines' 
							AND (indexdef LIKE '%sk_uid%' OR indexdef LIKE '%sku_id%')
						)
						LOOP
							EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
						END LOOP;
					END $$;
				`)
				
				if err := tx.Exec("ALTER TABLE stock_transaction_lines RENAME COLUMN sk_uid TO sku_id").Error; err != nil {
					return err
				}
			}

			// Recreate index for stock_transaction_lines
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_stock_line_sku ON stock_transaction_lines(sku_id)")

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Rollback is not recommended for this migration
			return nil
		},
	})
}

