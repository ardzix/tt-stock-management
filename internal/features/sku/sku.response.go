package sku

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

// SKUResponse represents the response for a single SKU
type SKUResponse struct {
	ID          uuid.UUID  `json:"id"`
	SKUCode     string     `json:"sku_code"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Category    string     `json:"category"`
	Unit        string     `json:"unit"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

// ToSKUResponse converts model.SKU to SKUResponse
func ToSKUResponse(sku *model.SKU) *SKUResponse {
	resp := &SKUResponse{
		ID:          sku.ID,
		SKUCode:     sku.SKUCode,
		Name:        sku.Name,
		Description: sku.Description,
		Category:    sku.Category,
		Unit:        sku.Unit,
		Status:      sku.Status,
		CreatedAt:   sku.CreatedAt,
		UpdatedAt:   sku.UpdatedAt,
	}

	if sku.DeletedAt.Valid {
		deletedAt := sku.DeletedAt.Time
		resp.DeletedAt = &deletedAt
	}

	return resp
}

// ListSKUResponse represents paginated response for SKU list
type ListSKUResponse struct {
	Data       []SKUResponse `json:"data"`
	Total      int64         `json:"total"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
	TotalPages int           `json:"total_pages"`
}
