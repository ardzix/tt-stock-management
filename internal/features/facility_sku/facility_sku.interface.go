package facility_sku

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
)

type FacilitySKURepository interface {
	Create(ctx context.Context, fs *model.FacilitySKU) error
	FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.FacilitySKU, error)
	FindByFacilityAndSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) (*model.FacilitySKU, error)
	ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID, req *ListFacilitySKURequest) ([]model.FacilitySKU, int64, error)
	Update(ctx context.Context, fs *model.FacilitySKU) error
	Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error
	GetFacilityCompanyID(ctx context.Context, facilityID uuid.UUID) (uuid.UUID, error)
}

type FacilitySKUService interface {
	AssignSKU(ctx context.Context, facilityID, companyID uuid.UUID, req *AssignSKURequest) (*FacilitySKUResponse, error)
	ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID, req *ListFacilitySKURequest) (*ListFacilitySKUResponse, error)
	UpdateThreshold(ctx context.Context, facilityID, skuID, companyID uuid.UUID, req *UpdateThresholdRequest) (*FacilitySKUResponse, error)
	UnassignSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) error
}
