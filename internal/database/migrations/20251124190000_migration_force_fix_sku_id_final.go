package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251124190000_migration_force_fix_sku_id_final",
		Migrate: func(tx *gorm.DB) error {
			// Force fix facility_skus table - ensure sku_id column exists and is correct
			// First, check current state
			var columnExists bool
			err := tx.Raw(`
				SELECT EXISTS (
					SELECT 1 
					FROM information_schema.columns 
					WHERE table_schema = 'public'
					AND table_name = 'facility_skus' 
					AND column_name = 'sku_id'
				)
			`).Scan(&columnExists).Error
			if err != nil {
				return err
			}

			// If sku_id doesn't exist, check if sk_uid exists and rename it
			if !columnExists {
				var skUidExists bool
				err = tx.Raw(`
					SELECT EXISTS (
						SELECT 1 
						FROM information_schema.columns 
						WHERE table_schema = 'public'
						AND table_name = 'facility_skus' 
						AND column_name = 'sk_uid'
					)
				`).Scan(&skUidExists).Error
				if err != nil {
					return err
				}

				if skUidExists {
					// Drop all constraints and indexes first
					tx.Exec(`
						DO $$ 
						DECLARE
							r RECORD;
						BEGIN
							-- Drop all constraints
							FOR r IN (
								SELECT conname 
								FROM pg_constraint 
								WHERE conrelid = 'facility_skus'::regclass
								AND (pg_get_constraintdef(oid) LIKE '%sk_uid%' OR pg_get_constraintdef(oid) LIKE '%sku_id%')
							)
							LOOP
								EXECUTE 'ALTER TABLE facility_skus DROP CONSTRAINT IF EXISTS ' || quote_ident(r.conname);
							END LOOP;
							
							-- Drop all indexes
							FOR r IN (
								SELECT indexname 
								FROM pg_indexes 
								WHERE schemaname = 'public'
								AND tablename = 'facility_skus' 
								AND (indexdef LIKE '%sk_uid%' OR indexdef LIKE '%sku_id%')
							)
							LOOP
								EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
							END LOOP;
						END $$;
					`)
					
					// Rename column
					if err := tx.Exec("ALTER TABLE facility_skus RENAME COLUMN sk_uid TO sku_id").Error; err != nil {
						return err
					}
				} else {
					// Neither exists, add sku_id column
					if err := tx.Exec("ALTER TABLE facility_skus ADD COLUMN sku_id UUID").Error; err != nil {
						return err
					}
				}
			}

			// Ensure column has correct type and constraints
			tx.Exec("ALTER TABLE facility_skus ALTER COLUMN sku_id SET NOT NULL")
			tx.Exec("ALTER TABLE facility_skus ALTER COLUMN sku_id SET DATA TYPE UUID USING sku_id::uuid")

			// Recreate indexes
			tx.Exec("CREATE INDEX IF NOT EXISTS idx_facility_sku_sku ON facility_skus(sku_id)")
			tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_facility_skus_unique ON facility_skus(company_id, facility_id, sku_id) WHERE deleted_at IS NULL")

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			return nil
		},
	})
}

