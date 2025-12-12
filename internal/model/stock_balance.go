package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StockStatusAvailable  = "available"
	StockStatusLow        = "low"
	StockStatusOutOfStock = "out_of_stock"
	StockStatusOverstock  = "overstock"
)

type StockBalance struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	CompanyID  uuid.UUID `gorm:"type:uuid;not null;index:idx_stock_balance_company" json:"company_id"`
	FacilityID uuid.UUID `gorm:"type:uuid;not null;index:idx_stock_balance_facility" json:"facility_id"`
	SkuId      uuid.UUID `gorm:"type:uuid;not null;index:idx_stock_balance_sku;column:sku_id" json:"sku_id"`
	OnHandQty  float64   `gorm:"type:decimal(15,2);not null;default:0" json:"on_hand_qty"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Relations
	Facility *Facility `gorm:"foreignKey:FacilityID" json:"facility,omitempty"`
	SKU      *SKU      `gorm:"foreignKey:SkuId;references:ID" json:"sku,omitempty"`
}

func (sb *StockBalance) BeforeCreate(tx *gorm.DB) error {
	if sb.ID == uuid.Nil {
		sb.ID = uuid.New()
	}
	return nil
}

func (StockBalance) TableName() string {
	return "stock_balances"
}

// GetStatus returns the stock status based on thresholds
func (sb *StockBalance) GetStatus(lowThreshold, maxThreshold float64) string {
	if sb.OnHandQty == 0 {
		return StockStatusOutOfStock
	}
	if sb.OnHandQty <= lowThreshold {
		return StockStatusLow
	}
	if maxThreshold > 0 && sb.OnHandQty > maxThreshold {
		return StockStatusOverstock
	}
	return StockStatusAvailable
}
