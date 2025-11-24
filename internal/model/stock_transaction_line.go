package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StockTransactionLine struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	TransactionID uuid.UUID `gorm:"type:uuid;not null;index:idx_stock_line_trx" json:"transaction_id"`
	FacilityID    uuid.UUID `gorm:"type:uuid;not null;index:idx_stock_line_facility" json:"facility_id"`
	SkuId         uuid.UUID `gorm:"type:uuid;not null;index:idx_stock_line_sku;column:sku_id" json:"sku_id"`
	Qty           float64   `gorm:"type:decimal(15,2);not null" json:"qty"`
	UOM           string    `gorm:"type:varchar(50);not null" json:"uom"`
	Note          string    `gorm:"type:text" json:"note"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Relations
	Facility *Facility `gorm:"foreignKey:FacilityID" json:"facility,omitempty"`
	SKU      *SKU      `gorm:"foreignKey:SkuId;references:ID" json:"sku,omitempty"`
}

func (stl *StockTransactionLine) BeforeCreate(tx *gorm.DB) error {
	if stl.ID == uuid.Nil {
		stl.ID = uuid.New()
	}
	return nil
}

func (StockTransactionLine) TableName() string {
	return "stock_transaction_lines"
}
