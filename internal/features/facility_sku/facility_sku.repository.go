package facility_sku

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type facilitySKURepository struct {
	db *gorm.DB
}

func NewFacilitySKURepository(db *gorm.DB) FacilitySKURepository {
	return &facilitySKURepository{db: db}
}

func (r *facilitySKURepository) Create(ctx context.Context, fs *model.FacilitySKU) error {
	return r.db.WithContext(ctx).Create(fs).Error
}

func (r *facilitySKURepository) FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.FacilitySKU, error) {
	var fs model.FacilitySKU
	err := r.db.WithContext(ctx).Preload("SKU").Where("id = ? AND company_id = ?", id, companyID).First(&fs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &fs, nil
}

func (r *facilitySKURepository) FindByFacilityAndSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) (*model.FacilitySKU, error) {
	var fs model.FacilitySKU
	err := r.db.WithContext(ctx).Preload("SKU").Where("facility_id = ? AND sku_id = ? AND company_id = ?", facilityID, skuID, companyID).First(&fs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &fs, nil
}

func (r *facilitySKURepository) ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]model.FacilitySKU, error) {
	var list []model.FacilitySKU
	err := r.db.WithContext(ctx).Preload("SKU").Where("facility_id = ? AND company_id = ?", facilityID, companyID).Find(&list).Error
	return list, err
}

func (r *facilitySKURepository) Update(ctx context.Context, fs *model.FacilitySKU) error {
	return r.db.WithContext(ctx).Save(fs).Error
}

func (r *facilitySKURepository) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ? AND company_id = ?", id, companyID).Delete(&model.FacilitySKU{}).Error
}
