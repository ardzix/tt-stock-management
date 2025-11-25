package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251125110000_migration_add_category_to_skus",
		Migrate: func(tx *gorm.DB) error {
			// Add Category to skus table
			if err := tx.Exec(`
				ALTER TABLE skus 
				ADD COLUMN IF NOT EXISTS category TEXT
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE skus 
				DROP COLUMN IF EXISTS category
			`).Error; err != nil {
				return err
			}

			return nil
		},
	})
}

