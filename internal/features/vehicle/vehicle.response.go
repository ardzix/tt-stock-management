package vehicle

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

type VehicleResponse struct {
	ID           uuid.UUID  `json:"id"`
	CompanyID    uuid.UUID  `json:"company_id"`
	FacilityID   uuid.UUID  `json:"facility_id"`
	FacilityName string     `json:"facility_name,omitempty"`
	VehicleID    string     `json:"vehicle_id"`
	LicensePlate string     `json:"license_plate"`
	Type         string     `json:"type"`
	Capacity     float64    `json:"capacity"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

func ToVehicleResponse(v *model.Vehicle) *VehicleResponse {
	resp := &VehicleResponse{
		ID:           v.ID,
		CompanyID:    v.CompanyID,
		FacilityID:   v.FacilityID,
		VehicleID:    v.VehicleID,
		LicensePlate: v.LicensePlate,
		Type:         v.Type,
		Capacity:     v.Capacity,
		Status:       v.Status,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}

	if v.Facility != nil {
		resp.FacilityName = v.Facility.Name
	}

	if v.DeletedAt.Valid {
		deletedAt := v.DeletedAt.Time
		resp.DeletedAt = &deletedAt
	}

	return resp
}

type ListVehicleResponse struct {
	Data       []VehicleResponse `json:"data"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
	TotalPages int               `json:"total_pages"`
}

