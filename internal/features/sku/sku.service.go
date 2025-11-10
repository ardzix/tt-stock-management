package sku

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
)

type skuService struct {
	repo SKURepository
}

// NewSKUService creates a new SKU service
func NewSKUService(repo SKURepository) SKUService {
	return &skuService{repo: repo}
}

func (s *skuService) Create(ctx context.Context, req *CreateSKURequest) (*SKUResponse, error) {
	// Check if SKU code already exists
	existing, err := s.repo.FindBySKUCode(ctx, req.SKUCode)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("SKU code already exists")
	}

	sku := &model.SKU{
		SKUCode:     req.SKUCode,
		Name:        req.Name,
		Description: req.Description,
		Unit:        req.Unit,
		Status:      "active",
	}

	if err := s.repo.Create(ctx, sku); err != nil {
		return nil, err
	}

	return ToSKUResponse(sku), nil
}

func (s *skuService) GetByID(ctx context.Context, id uuid.UUID) (*SKUResponse, error) {
	sku, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if sku == nil {
		return nil, errors.New("SKU not found")
	}

	return ToSKUResponse(sku), nil
}

func (s *skuService) List(ctx context.Context, req *ListSKURequest) (*ListSKUResponse, error) {
	skus, total, err := s.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	skuResponses := make([]SKUResponse, 0, len(skus))
	for _, sku := range skus {
		skuResponses = append(skuResponses, *ToSKUResponse(&sku))
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &ListSKUResponse{
		Data:       skuResponses,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *skuService) Update(ctx context.Context, id uuid.UUID, req *UpdateSKURequest) (*SKUResponse, error) {
	sku, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if sku == nil {
		return nil, errors.New("SKU not found")
	}

	sku.Name = req.Name
	sku.Description = req.Description
	sku.Unit = req.Unit
	sku.Status = req.Status

	if err := s.repo.Update(ctx, sku); err != nil {
		return nil, err
	}

	return ToSKUResponse(sku), nil
}

func (s *skuService) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	// Check if SKU exists
	sku, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if sku == nil {
		return errors.New("SKU not found")
	}

	// Check if SKU has stock
	hasStock, err := s.repo.HasStock(ctx, id, companyID)
	if err != nil {
		return err
	}
	if hasStock {
		return errors.New("cannot delete SKU with existing stock")
	}

	return s.repo.Delete(ctx, id)
}
