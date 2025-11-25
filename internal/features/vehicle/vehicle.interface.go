package vehicle

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VehicleRepository interface {
	Create(ctx context.Context, vehicle *model.Vehicle) error
	FindByID(ctx context.Context, id, companyID uuid.UUID) (*model.Vehicle, error)
	FindByVehicleID(ctx context.Context, vehicleID string, companyID uuid.UUID) (*model.Vehicle, error)
	FindByLicensePlate(ctx context.Context, licensePlate string, companyID uuid.UUID) (*model.Vehicle, error)
	FindByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]*model.Vehicle, error)
	List(ctx context.Context, req *ListVehicleRequest, companyID uuid.UUID) ([]*model.Vehicle, int64, error)
	Update(ctx context.Context, vehicle *model.Vehicle) error
	Delete(ctx context.Context, id, companyID uuid.UUID) error
	BeginTx(ctx context.Context) *gorm.DB
}

type VehicleService interface {
	Create(ctx context.Context, companyID, userID uuid.UUID, req *CreateVehicleRequest) (*VehicleResponse, error)
	GetByID(ctx context.Context, id, companyID uuid.UUID) (*VehicleResponse, error)
	ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]VehicleResponse, error)
	List(ctx context.Context, req *ListVehicleRequest, companyID uuid.UUID) (*ListVehicleResponse, error)
	Update(ctx context.Context, id, companyID uuid.UUID, req *UpdateVehicleRequest) (*VehicleResponse, error)
	Delete(ctx context.Context, id, companyID uuid.UUID) error
}

