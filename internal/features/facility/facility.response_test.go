package facility

import (
	"StockManagementServer/internal/model"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestToFacilityResponse(t *testing.T) {
	tests := []struct {
		name     string
		facility *model.Facility
		validate func(*testing.T, *FacilityResponse)
	}{
		{
			name: "success convert facility to response",
			facility: &model.Facility{
				ID:        uuid.New(),
				CompanyID: uuid.New(),
				Code:      "WH001",
				Name:      "Warehouse 1",
				Address:   "Jakarta",
				Status:    "active",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				DeletedAt: gorm.DeletedAt{Valid: false},
			},
			validate: func(t *testing.T, resp *FacilityResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "WH001", resp.Code)
				assert.Equal(t, "Warehouse 1", resp.Name)
				assert.Equal(t, "active", resp.Status)
				assert.Nil(t, resp.DeletedAt)
			},
		},
		{
			name: "success convert facility with DeletedAt",
			facility: &model.Facility{
				ID:        uuid.New(),
				CompanyID: uuid.New(),
				Code:      "WH002",
				Name:      "Deleted Warehouse",
				Address:   "Bandung",
				Status:    "inactive",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				DeletedAt: gorm.DeletedAt{Valid: true, Time: time.Now()},
			},
			validate: func(t *testing.T, resp *FacilityResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "WH002", resp.Code)
				assert.NotNil(t, resp.DeletedAt)
			},
		},
		{
			name: "success convert facility with empty address",
			facility: &model.Facility{
				ID:        uuid.New(),
				CompanyID: uuid.New(),
				Code:      "WH003",
				Name:      "Warehouse 3",
				Address:   "",
				Status:    "active",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				DeletedAt: gorm.DeletedAt{Valid: false},
			},
			validate: func(t *testing.T, resp *FacilityResponse) {
				assert.NotNil(t, resp)
				assert.Equal(t, "", resp.Address)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToFacilityResponse(tt.facility)
			tt.validate(t, result)
		})
	}
}

