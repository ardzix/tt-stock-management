package vehicle

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type vehicleRepository struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) VehicleRepository {
	return &vehicleRepository{db: db}
}

func (r *vehicleRepository) Create(ctx context.Context, vehicle *model.Vehicle) error {
	return r.db.WithContext(ctx).Create(vehicle).Error
}

func (r *vehicleRepository) FindByID(ctx context.Context, id, companyID uuid.UUID) (*model.Vehicle, error) {
	var vehicle model.Vehicle
	err := r.db.WithContext(ctx).
		Preload("Facility").
		Where("id = ? AND company_id = ? AND deleted_at IS NULL", id, companyID).
		First(&vehicle).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &vehicle, nil
}

func (r *vehicleRepository) FindByVehicleID(ctx context.Context, vehicleID string, companyID uuid.UUID) (*model.Vehicle, error) {
	var vehicle model.Vehicle
	err := r.db.WithContext(ctx).
		Where("vehicle_id = ? AND company_id = ? AND deleted_at IS NULL", vehicleID, companyID).
		First(&vehicle).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &vehicle, nil
}

func (r *vehicleRepository) FindByLicensePlate(ctx context.Context, licensePlate string, companyID uuid.UUID) (*model.Vehicle, error) {
	var vehicle model.Vehicle
	err := r.db.WithContext(ctx).
		Where("license_plate = ? AND company_id = ? AND deleted_at IS NULL", licensePlate, companyID).
		First(&vehicle).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &vehicle, nil
}

func (r *vehicleRepository) FindByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]*model.Vehicle, error) {
	var vehicles []*model.Vehicle
	err := r.db.WithContext(ctx).
		Preload("Facility").
		Where("facility_id = ? AND company_id = ? AND deleted_at IS NULL", facilityID, companyID).
		Order("created_at DESC").
		Find(&vehicles).Error
	return vehicles, err
}

func (r *vehicleRepository) List(ctx context.Context, req *ListVehicleRequest, companyID uuid.UUID) ([]*model.Vehicle, int64, error) {
	var vehicles []*model.Vehicle
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Vehicle{}).
		Where("company_id = ? AND deleted_at IS NULL", companyID)

	// Apply filters
	if req.FacilityID != "" {
		facilityID, err := uuid.Parse(req.FacilityID)
		if err == nil {
			query = query.Where("facility_id = ?", facilityID)
		}
	}

	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("vehicle_id ILIKE ? OR license_plate ILIKE ?", searchPattern, searchPattern)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	// Get data with preload
	err := query.Preload("Facility").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&vehicles).Error

	return vehicles, total, err
}

func (r *vehicleRepository) Update(ctx context.Context, vehicle *model.Vehicle) error {
	return r.db.WithContext(ctx).Save(vehicle).Error
}

func (r *vehicleRepository) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND company_id = ?", id, companyID).
		Delete(&model.Vehicle{}).Error
}

func (r *vehicleRepository) BeginTx(ctx context.Context) *gorm.DB {
	return config.GetDBConnection().WithContext(ctx).Begin()
}

