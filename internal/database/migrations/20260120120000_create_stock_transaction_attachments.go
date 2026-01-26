package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20260120120000_create_stock_transaction_attachments",
		Migrate: func(tx *gorm.DB) error {
			// Create stock_transaction_attachments table if not exists
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS stock_transaction_attachments (
					id UUID PRIMARY KEY,
					transaction_id UUID NOT NULL REFERENCES stock_transactions(id) ON DELETE CASCADE,
					file_name VARCHAR(255) NOT NULL,
					file_type VARCHAR(100) NOT NULL,
					file_size BIGINT NOT NULL,
					storage_path TEXT NOT NULL,
					storage_url TEXT,
					created_by UUID NOT NULL,
					created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
					deleted_at TIMESTAMPTZ
				);
				CREATE INDEX IF NOT EXISTS idx_stock_trx_attachments_trx_id ON stock_transaction_attachments(transaction_id);
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if err := tx.Exec(`DROP TABLE IF EXISTS stock_transaction_attachments;`).Error; err != nil {
				return err
			}
			return nil
		},
	})
}




