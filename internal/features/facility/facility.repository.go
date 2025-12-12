package facility

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type facilityRepository struct {
	db *gorm.DB
}

func NewFacilityRepository(db *gorm.DB) FacilityRepository {
	return &facilityRepository{db: db}
}

func (r *facilityRepository) Create(ctx context.Context, facility *model.Facility) error {
	return r.db.WithContext(ctx).Create(facility).Error
}

func (r *facilityRepository) FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.Facility, error) {
	var facility model.Facility
	err := r.db.WithContext(ctx).Where("id = ? AND company_id = ? AND deleted_at IS NULL", id, companyID).First(&facility).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &facility, nil
}

func (r *facilityRepository) FindByCode(ctx context.Context, code string, companyID uuid.UUID) (*model.Facility, error) {
	var facility model.Facility
	err := r.db.WithContext(ctx).Where("code = ? AND company_id = ? AND deleted_at IS NULL", code, companyID).First(&facility).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &facility, nil
}

func (r *facilityRepository) List(ctx context.Context, companyID uuid.UUID, req *ListFacilityRequest) ([]model.Facility, int64, error) {
	var facilities []model.Facility
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Facility{}).
		Where("company_id = ? AND deleted_at IS NULL", companyID)

	if req.Search != "" {
		query = query.Where("code ILIKE ? OR name ILIKE ?", "%"+req.Search+"%", "%"+req.Search+"%")
	}

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit
	err := query.Offset(offset).Limit(req.Limit).Order("created_at DESC").Find(&facilities).Error

	return facilities, total, err
}

func (r *facilityRepository) Update(ctx context.Context, facility *model.Facility) error {
	return r.db.WithContext(ctx).Save(facility).Error
}

func (r *facilityRepository) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ? AND company_id = ?", id, companyID).Delete(&model.Facility{}).Error
}

func (r *facilityRepository) HasStock(ctx context.Context, facilityID uuid.UUID, companyID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.StockBalance{}).
		Where("facility_id = ? AND company_id = ? AND on_hand_qty > 0", facilityID, companyID).
		Count(&count).Error

	return count > 0, err
}
