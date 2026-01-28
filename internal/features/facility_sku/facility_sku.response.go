package facility_sku

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

type FacilitySKUResponse struct {
	ID                 uuid.UUID `json:"id"`
	FacilityID         uuid.UUID `json:"facility_id"`
	SKUID              uuid.UUID `json:"sku_id"`
	SKUCode            string    `json:"sku_code,omitempty"`
	SKUName            string    `json:"sku_name,omitempty"`
	Description        string    `json:"description"`
	LowStockThreshold  float64   `json:"low_stock_threshold"`
	HighStockThreshold float64   `json:"high_stock_threshold"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func ToFacilitySKUResponse(fs *model.FacilitySKU) *FacilitySKUResponse {
	resp := &FacilitySKUResponse{
		ID:                 fs.ID,
		FacilityID:         fs.FacilityID,
		SKUID:              fs.SkuId,
		Description:        fs.Description,
		LowStockThreshold:  fs.LowStockThreshold,
		HighStockThreshold: fs.HighStockThreshold,
		Status:             fs.Status,
		CreatedAt:          fs.CreatedAt,
		UpdatedAt:          fs.UpdatedAt,
	}

	if fs.SKU != nil {
		resp.SKUCode = fs.SKU.SKUCode
		resp.SKUName = fs.SKU.Name
	}

	return resp
}

type ListFacilitySKUResponse struct {
	Data       []FacilitySKUResponse `json:"data"`
	Total      int64                  `json:"total"`
	Page       int                    `json:"page"`
	Limit      int                    `json:"limit"`
	TotalPages int                    `json:"total_pages"`
}
