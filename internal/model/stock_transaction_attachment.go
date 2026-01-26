package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StockTransactionAttachment stores metadata for files attached to a stock transaction.
// The physical file is stored in object storage (e.g. S3), identified by StoragePath.
type StockTransactionAttachment struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	TransactionID uuid.UUID      `gorm:"type:uuid;not null;index" json:"transaction_id"`
	FileName      string         `gorm:"type:varchar(255);not null" json:"file_name"`
	FileType      string         `gorm:"type:varchar(100);not null" json:"file_type"`
	FileSize      int64          `gorm:"not null" json:"file_size"`
	StoragePath   string         `gorm:"type:text;not null" json:"storage_path"`
	StorageURL    string         `gorm:"type:text" json:"storage_url,omitempty"`
	CreatedBy     uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt     time.Time      `json:"created_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (a *StockTransactionAttachment) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (StockTransactionAttachment) TableName() string {
	return "stock_transaction_attachments"
}




