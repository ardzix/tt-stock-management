package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FacilitySKU struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	CompanyID          uuid.UUID      `gorm:"type:uuid;not null;index:idx_facility_sku_company" json:"company_id"`
	FacilityID         uuid.UUID      `gorm:"type:uuid;not null;index:idx_facility_sku_facility" json:"facility_id"`
	SkuId              uuid.UUID      `gorm:"type:uuid;not null;index:idx_facility_sku_sku;column:sku_id" json:"sku_id"`
	Description        string         `gorm:"type:text" json:"description"`
	LowStockThreshold  float64        `gorm:"type:decimal(15,2);default:0" json:"low_stock_threshold"`
	HighStockThreshold float64        `gorm:"type:decimal(15,2);default:0" json:"high_stock_threshold"`
	Status             string         `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations (loaded manually to avoid GORM naming issues)
	Facility *Facility `gorm:"-" json:"facility,omitempty"`
	SKU      *SKU      `gorm:"-" json:"sku,omitempty"`
}

// BeforeCreate hook disabled - using raw SQL instead
// func (fs *FacilitySKU) BeforeCreate(tx *gorm.DB) error {
// 	if fs.ID == uuid.Nil {
// 		fs.ID = uuid.New()
// 	}
// 	return nil
// }

func (FacilitySKU) TableName() string {
	return "facility_skus"
}
