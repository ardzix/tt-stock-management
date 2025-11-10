package sku

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
)

// SKURepository defines the interface for SKU data access
type SKURepository interface {
	Create(ctx context.Context, sku *model.SKU) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.SKU, error)
	FindBySKUCode(ctx context.Context, skuCode string) (*model.SKU, error)
	List(ctx context.Context, req *ListSKURequest) ([]model.SKU, int64, error)
	Update(ctx context.Context, sku *model.SKU) error
	Delete(ctx context.Context, id uuid.UUID) error
	HasStock(ctx context.Context, skuID uuid.UUID, companyID uuid.UUID) (bool, error)
}

// SKUService defines the interface for SKU business logic
type SKUService interface {
	Create(ctx context.Context, req *CreateSKURequest) (*SKUResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*SKUResponse, error)
	List(ctx context.Context, req *ListSKURequest) (*ListSKUResponse, error)
	Update(ctx context.Context, id uuid.UUID, req *UpdateSKURequest) (*SKUResponse, error)
	Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error
}
