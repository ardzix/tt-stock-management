package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	VehicleTypeTruck  = "Truck"
	VehicleTypeVan    = "Van"
	VehicleTypePickup = "Pickup"
)

type Vehicle struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	CompanyID    uuid.UUID      `gorm:"type:uuid;not null;index:idx_vehicle_company" json:"company_id"`
	FacilityID   uuid.UUID      `gorm:"type:uuid;not null;index:idx_vehicle_facility" json:"facility_id"`
	VehicleID    string         `gorm:"type:varchar(100);not null" json:"vehicle_id"` // Custom vehicle ID from user
	LicensePlate string         `gorm:"type:varchar(50);not null" json:"license_plate"`
	Type         string         `gorm:"type:varchar(20);not null" json:"type"` // Truck, Van, Pickup
	Capacity     float64        `gorm:"type:decimal(15,2);default:0" json:"capacity"`
	Status       string         `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Facility *Facility `gorm:"foreignKey:FacilityID" json:"facility,omitempty"`
}

func (v *Vehicle) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

func (Vehicle) TableName() string {
	return "vehicles"
}

