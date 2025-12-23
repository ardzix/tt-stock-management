package sku

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type skuRepository struct {
	db *gorm.DB
}

// NewSKURepository creates a new SKU repository
func NewSKURepository(db *gorm.DB) SKURepository {
	return &skuRepository{db: db}
}

func (r *skuRepository) Create(ctx context.Context, sku *model.SKU) error {
	return r.db.WithContext(ctx).Create(sku).Error
}

func (r *skuRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.SKU, error) {
	var sku model.SKU
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&sku).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

func (r *skuRepository) FindBySKUCode(ctx context.Context, skuCode string) (*model.SKU, error) {
	var sku model.SKU
	err := r.db.WithContext(ctx).Where("sku_code = ? AND deleted_at IS NULL", skuCode).First(&sku).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

func (r *skuRepository) List(ctx context.Context, req *ListSKURequest) ([]model.SKU, int64, error) {
	var skus []model.SKU
	var total int64

	query := r.db.WithContext(ctx).Model(&model.SKU{}).
		Where("deleted_at IS NULL")

	// Apply filters
	if req.Search != "" {
		query = query.Where("sku_code ILIKE ? OR name ILIKE ?", "%"+req.Search+"%", "%"+req.Search+"%")
	}

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit
	err := query.Offset(offset).Limit(req.Limit).Order("created_at DESC").Find(&skus).Error

	return skus, total, err
}

func (r *skuRepository) Update(ctx context.Context, sku *model.SKU) error {
	return r.db.WithContext(ctx).Save(sku).Error
}

func (r *skuRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.SKU{}, "id = ?", id).Error
}

// HasStock checks if SKU has any stock in any facility for the given company
// Returns true if there is any stock balance with on_hand_qty > 0
// Note: on_hand_qty = 0 is considered as no stock, so SKU can be deleted
// Using ROUND to handle potential floating point precision issues
func (r *skuRepository) HasStock(ctx context.Context, skuID uuid.UUID, companyID uuid.UUID) (bool, error) {
	var count int64
	// Check if there is any stock balance with on_hand_qty > 0
	// Using ROUND(on_hand_qty, 2) > 0 to handle decimal precision correctly
	// This ensures that 0.00 is treated as 0, not as having stock
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) 
		FROM stock_balances 
		WHERE sku_id = ? 
			AND company_id = ? 
			AND ROUND(on_hand_qty, 2) > 0
	`, skuID, companyID).Scan(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
