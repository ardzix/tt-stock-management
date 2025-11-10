package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type StockTransactionLine struct {
	ID            string  `gorm:"type:uuid;primary_key"`
	TransactionID string  `gorm:"type:uuid;not null;index:idx_stock_line_trx"`
	FacilityID    string  `gorm:"type:uuid;not null;index:idx_stock_line_facility"`
	SKUID         string  `gorm:"type:uuid;not null;index:idx_stock_line_sku"`
	Qty           float64 `gorm:"type:decimal(15,2);not null"`
	UOM           string  `gorm:"type:varchar(50);not null"`
	Note          string  `gorm:"type:text"`
	CreatedAt     string  `gorm:"type:timestamptz"`
	UpdatedAt     string  `gorm:"type:timestamptz"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110174859_migration_create_stock_transaction_lines_table",
		Migrate: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&StockTransactionLine{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("stock_transaction_lines")
		},
	})
}
