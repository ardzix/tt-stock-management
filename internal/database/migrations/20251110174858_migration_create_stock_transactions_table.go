package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type StockTransaction struct {
	ID             string `gorm:"type:uuid;primary_key"`
	CompanyID      string `gorm:"type:uuid;not null;index:idx_stock_trx_company"`
	TrxNo          string `gorm:"type:varchar(100);not null"`
	TrxType        string `gorm:"type:varchar(20);not null"` // IN, OUT, ADJUST_IN, ADJUST_OUT
	TrxDate        string `gorm:"type:date;not null;index:idx_stock_trx_date"`
	ReferenceNo    string `gorm:"type:varchar(100)"`
	ReferenceType  string `gorm:"type:varchar(50)"`
	Note           string `gorm:"type:text"`
	IdempotencyKey string `gorm:"type:varchar(100);index"`
	CreatedBy      string `gorm:"type:uuid;not null"`
	CreatedAt      string `gorm:"type:timestamptz"`
	UpdatedAt      string `gorm:"type:timestamptz"`
	DeletedAt      string `gorm:"type:timestamptz;index"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110174858_migration_create_stock_transactions_table",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&StockTransaction{}); err != nil {
				return err
			}
			// Add unique constraint for company_id + trx_no
			if err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_trx_company_no ON stock_transactions(company_id, trx_no) WHERE deleted_at IS NULL").Error; err != nil {
				return err
			}
			// Add unique constraint for idempotency_key
			return tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_stock_trx_idempotency ON stock_transactions(company_id, idempotency_key) WHERE deleted_at IS NULL AND idempotency_key IS NOT NULL").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("stock_transactions")
		},
	})
}
