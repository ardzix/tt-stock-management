package facility

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

type FacilityResponse struct {
	ID        uuid.UUID  `json:"id"`
	CompanyID uuid.UUID  `json:"company_id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	City      string     `json:"city"`
	Capacity  float64    `json:"capacity"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

func ToFacilityResponse(f *model.Facility) *FacilityResponse {
	resp := &FacilityResponse{
		ID:        f.ID,
		CompanyID: f.CompanyID,
		Code:      f.Code,
		Name:      f.Name,
		Address:   f.Address,
		City:      f.City,
		Capacity:  f.Capacity,
		Status:    f.Status,
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
	}

	if f.DeletedAt.Valid {
		deletedAt := f.DeletedAt.Time
		resp.DeletedAt = &deletedAt
	}

	return resp
}

type ListFacilityResponse struct {
	Data       []FacilityResponse `json:"data"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	TotalPages int                `json:"total_pages"`
}
