package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FacilitySKU struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	CompanyID         uuid.UUID      `gorm:"type:uuid;not null;index:idx_facility_sku_company" json:"company_id"`
	FacilityID        uuid.UUID      `gorm:"type:uuid;not null;index:idx_facility_sku_facility" json:"facility_id"`
	SKUID             uuid.UUID      `gorm:"type:uuid;not null;index:idx_facility_sku_sku" json:"sku_id"`
	LowStockThreshold float64        `gorm:"type:decimal(15,2);default:0" json:"low_stock_threshold"`
	Status            string         `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Facility *Facility `gorm:"foreignKey:FacilityID" json:"facility,omitempty"`
	SKU      *SKU      `gorm:"foreignKey:SKUID" json:"sku,omitempty"`
}

func (fs *FacilitySKU) BeforeCreate(tx *gorm.DB) error {
	if fs.ID == uuid.Nil {
		fs.ID = uuid.New()
	}
	return nil
}

func (FacilitySKU) TableName() string {
	return "facility_skus"
}
