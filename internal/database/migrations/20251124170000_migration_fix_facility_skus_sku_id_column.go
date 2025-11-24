package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251124170000_migration_fix_facility_skus_sku_id_column",
		Migrate: func(tx *gorm.DB) error {
			// Check if column sk_uid exists and rename it to sku_id
			// This handles the case where the column was created with wrong name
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
				// Drop the old unique index if it exists
				tx.Exec("DROP INDEX IF EXISTS idx_facility_skus_unique")
				
				// Drop any foreign key constraints that might reference sk_uid
				tx.Exec(`
					DO $$ 
					DECLARE
						r RECORD;
					BEGIN
						FOR r IN (SELECT conname, conrelid::regclass 
								  FROM pg_constraint 
								  WHERE conrelid = 'facility_skus'::regclass 
								  AND contype = 'f'
								  AND (pg_get_constraintdef(oid) LIKE '%sk_uid%' OR pg_get_constraintdef(oid) LIKE '%sku_id%'))
						LOOP
							EXECUTE 'ALTER TABLE facility_skus DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
						END LOOP;
					END $$;
				`)
				
				// Rename column from sk_uid to sku_id
				if err := tx.Exec("ALTER TABLE facility_skus RENAME COLUMN sk_uid TO sku_id").Error; err != nil {
					return err
				}
				
				// Recreate the unique index with correct column name
				if err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_facility_skus_unique ON facility_skus(company_id, facility_id, sku_id) WHERE deleted_at IS NULL").Error; err != nil {
					return err
				}
			}
			
			// Also ensure the column is named sku_id even if it was never sk_uid
			// Check if column sku_id exists, if not and sk_uid doesn't exist either, the table might need to be recreated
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
				// Column doesn't exist, might need to add it
				// But this shouldn't happen if migration ran correctly
				return nil
			}

			// Also check and fix stock_balances table if needed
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
				// Check if sku_id already exists
				var skuIdExists bool
				tx.Raw(`
					SELECT EXISTS (
						SELECT 1 
						FROM information_schema.columns 
						WHERE table_name = 'stock_balances' 
						AND column_name = 'sku_id'
					)
				`).Scan(&skuIdExists)
				
				if skuIdExists {
					// Both exist, copy data from sk_uid to sku_id if sku_id is NULL, then drop sk_uid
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
				} else {
					// Only sk_uid exists, rename it
					// Drop the old unique index if it exists
					tx.Exec("DROP INDEX IF EXISTS idx_stock_balance_unique")
					
					// Rename column from sk_uid to sku_id
					if err := tx.Exec("ALTER TABLE stock_balances RENAME COLUMN sk_uid TO sku_id").Error; err != nil {
						return err
					}
				}
				
				// Recreate the unique index with correct column name
				if err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_balance_unique ON stock_balances(company_id, facility_id, sku_id)").Error; err != nil {
					return err
				}
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Rollback: rename back to sk_uid (if needed)
			// Note: This is a one-way migration in practice
			return nil
		},
	})
}

