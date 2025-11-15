package sku

import (
	"StockManagementServer/internal/model"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestToSKUResponse(t *testing.T) {
	tests := []struct {
		name     string
		sku      *model.SKU
		validate func(*testing.T, *SKUResponse)
	}{
		{
			name: "success convert SKU to response",
			sku: &model.SKU{
				ID:          uuid.New(),
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
				Status:      "active",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				DeletedAt:   gorm.DeletedAt{Valid: false},
			},
			validate: func(t *testing.T, resp *SKUResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "SKU001", resp.SKUCode)
				assert.Equal(t, "Test SKU", resp.Name)
				assert.Equal(t, "active", resp.Status)
				assert.Nil(t, resp.DeletedAt)
			},
		},
		{
			name: "success convert SKU with DeletedAt",
			sku: &model.SKU{
				ID:          uuid.New(),
				SKUCode:     "SKU002",
				Name:        "Deleted SKU",
				Description: "Deleted Description",
				Unit:        "box",
				Status:      "inactive",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				DeletedAt:   gorm.DeletedAt{Valid: true, Time: time.Now()},
			},
			validate: func(t *testing.T, resp *SKUResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "SKU002", resp.SKUCode)
				assert.Equal(t, "Deleted SKU", resp.Name)
				assert.NotNil(t, resp.DeletedAt)
			},
		},
		{
			name: "success convert SKU with empty description",
			sku: &model.SKU{
				ID:          uuid.New(),
				SKUCode:     "SKU003",
				Name:        "Test SKU",
				Description: "",
				Unit:        "pcs",
				Status:      "active",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				DeletedAt:   gorm.DeletedAt{Valid: false},
			},
			validate: func(t *testing.T, resp *SKUResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "", resp.Description)
			},
		},
		{
			name: "success convert SKU with all fields populated",
			sku: &model.SKU{
				ID:          uuid.New(),
				SKUCode:     "SKU004",
				Name:        "Complete SKU",
				Description: "Complete Description",
				Unit:        "kg",
				Status:      "active",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				DeletedAt:   gorm.DeletedAt{Valid: false},
			},
			validate: func(t *testing.T, resp *SKUResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "SKU004", resp.SKUCode)
				assert.Equal(t, "Complete SKU", resp.Name)
				assert.Equal(t, "Complete Description", resp.Description)
				assert.Equal(t, "kg", resp.Unit)
				assert.Equal(t, "active", resp.Status)
				assert.NotZero(t, resp.CreatedAt)
				assert.NotZero(t, resp.UpdatedAt)
				assert.Nil(t, resp.DeletedAt)
			},
		},
		{
			name: "success convert SKU with inactive status",
			sku: &model.SKU{
				ID:          uuid.New(),
				SKUCode:     "SKU005",
				Name:        "Inactive SKU",
				Description: "Inactive Description",
				Unit:        "pcs",
				Status:      "inactive",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				DeletedAt:   gorm.DeletedAt{Valid: false},
			},
			validate: func(t *testing.T, resp *SKUResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "inactive", resp.Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToSKUResponse(tt.sku)
			tt.validate(t, result)
		})
	}
}

