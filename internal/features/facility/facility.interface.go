package facility

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
)

type FacilityRepository interface {
	Create(ctx context.Context, facility *model.Facility) error
	FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.Facility, error)
	FindByCode(ctx context.Context, code string, companyID uuid.UUID) (*model.Facility, error)
	List(ctx context.Context, companyID uuid.UUID, req *ListFacilityRequest) ([]model.Facility, int64, error)
	Update(ctx context.Context, facility *model.Facility) error
	Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error
	HasStock(ctx context.Context, facilityID uuid.UUID, companyID uuid.UUID) (bool, error)
}

type FacilityService interface {
	Create(ctx context.Context, companyID uuid.UUID, req *CreateFacilityRequest) (*FacilityResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*FacilityResponse, error)
	List(ctx context.Context, companyID uuid.UUID, req *ListFacilityRequest) (*ListFacilityResponse, error)
	Update(ctx context.Context, id uuid.UUID, companyID uuid.UUID, req *UpdateFacilityRequest) (*FacilityResponse, error)
	Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error
}
