package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251124200000_migration_cleanup_sku_columns",
		Migrate: func(tx *gorm.DB) error {
			// Fix facility_skus table
			// Check if both sk_uid and sku_id exist
			var skUidExists, skuIdExists bool
			
			tx.Raw(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'facility_skus' AND column_name = 'sk_uid'
				)
			`).Scan(&skUidExists)
			
			tx.Raw(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'facility_skus' AND column_name = 'sku_id'
				)
			`).Scan(&skuIdExists)
			
			if skUidExists && skuIdExists {
				// Both exist, copy data from sk_uid to sku_id if sku_id is NULL
				tx.Exec("UPDATE facility_skus SET sku_id = sk_uid WHERE sku_id IS NULL")
				
				// Drop constraints and indexes referencing sk_uid
				tx.Exec(`
					DO $$ 
					DECLARE r RECORD;
					BEGIN
						FOR r IN (
							SELECT conname FROM pg_constraint 
							WHERE conrelid = 'facility_skus'::regclass 
							AND pg_get_constraintdef(oid) LIKE '%sk_uid%'
						)
						LOOP
							EXECUTE 'ALTER TABLE facility_skus DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
						
						FOR r IN (
							SELECT indexname FROM pg_indexes 
							WHERE tablename = 'facility_skus' AND indexdef LIKE '%sk_uid%'
						)
						LOOP
							EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
						END LOOP;
					END $$;
				`)
				
				// Drop sk_uid column
				tx.Exec("ALTER TABLE facility_skus DROP COLUMN IF EXISTS sk_uid")
			}
			
			// Fix stock_balances table
			tx.Raw(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'stock_balances' AND column_name = 'sk_uid'
				)
			`).Scan(&skUidExists)
			
			tx.Raw(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'stock_balances' AND column_name = 'sku_id'
				)
			`).Scan(&skuIdExists)
			
			if skUidExists && skuIdExists {
				// Both exist, copy data from sk_uid to sku_id if sku_id is NULL
				tx.Exec("UPDATE stock_balances SET sku_id = sk_uid WHERE sku_id IS NULL")
				
				// Drop constraints and indexes referencing sk_uid
				tx.Exec(`
					DO $$ 
					DECLARE r RECORD;
					BEGIN
						FOR r IN (
							SELECT conname FROM pg_constraint 
							WHERE conrelid = 'stock_balances'::regclass 
							AND pg_get_constraintdef(oid) LIKE '%sk_uid%'
						)
						LOOP
							EXECUTE 'ALTER TABLE stock_balances DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
						
						FOR r IN (
							SELECT indexname FROM pg_indexes 
							WHERE tablename = 'stock_balances' AND indexdef LIKE '%sk_uid%'
						)
						LOOP
							EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
						END LOOP;
					END $$;
				`)
				
				// Drop sk_uid column
				tx.Exec("ALTER TABLE stock_balances DROP COLUMN IF EXISTS sk_uid")
			}
			
			// Fix stock_transaction_lines table
			tx.Raw(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'stock_transaction_lines' AND column_name = 'sk_uid'
				)
			`).Scan(&skUidExists)
			
			tx.Raw(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'stock_transaction_lines' AND column_name = 'sku_id'
				)
			`).Scan(&skuIdExists)
			
			if skUidExists && skuIdExists {
				// Both exist, copy data from sk_uid to sku_id if sku_id is NULL
				tx.Exec("UPDATE stock_transaction_lines SET sku_id = sk_uid WHERE sku_id IS NULL")
				
				// Drop constraints and indexes referencing sk_uid
				tx.Exec(`
					DO $$ 
					DECLARE r RECORD;
					BEGIN
						FOR r IN (
							SELECT conname FROM pg_constraint 
							WHERE conrelid = 'stock_transaction_lines'::regclass 
							AND pg_get_constraintdef(oid) LIKE '%sk_uid%'
						)
						LOOP
							EXECUTE 'ALTER TABLE stock_transaction_lines DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
						
						FOR r IN (
							SELECT indexname FROM pg_indexes 
							WHERE tablename = 'stock_transaction_lines' AND indexdef LIKE '%sk_uid%'
						)
						LOOP
							EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
						END LOOP;
					END $$;
				`)
				
				// Drop sk_uid column
				tx.Exec("ALTER TABLE stock_transaction_lines DROP COLUMN IF EXISTS sk_uid")
			}
			
			// Ensure indexes exist for sku_id
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_facility_sku_sku ON facility_skus(sku_id)")
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_stock_balance_sku ON stock_balances(sku_id)")
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_stock_line_sku ON stock_transaction_lines(sku_id)")
			
			// Ensure unique constraints exist
			tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_facility_skus_unique ON facility_skus(company_id, facility_id, sku_id) WHERE deleted_at IS NULL")
			tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_balance_unique ON stock_balances(company_id, facility_id, sku_id)")
			
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			return nil
		},
	})
}

