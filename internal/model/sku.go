package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SKU struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	SKUCode     string         `gorm:"type:varchar(100);not null;uniqueIndex" json:"sku_code"`
	Name        string         `gorm:"type:varchar(255);not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Category    string         `gorm:"type:text" json:"category"`
	Unit        string         `gorm:"type:varchar(50);not null" json:"unit"`
	Status      string         `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (s *SKU) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (SKU) TableName() string {
	return "skus"
}
