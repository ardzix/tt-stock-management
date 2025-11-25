package stock

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

type StockLineResponse struct {
	ID           uuid.UUID `json:"id"`
	FacilityID   uuid.UUID `json:"facility_id"`
	FacilityName string    `json:"facility_name,omitempty"`
	SKUID        uuid.UUID `json:"sku_id"`
	SKUCode      string    `json:"sku_code,omitempty"`
	SKUName      string    `json:"sku_name,omitempty"`
	Qty          float64   `json:"qty"`
	UOM          string    `json:"uom"`
	Note         string    `json:"note"`
}

type StockTransactionResponse struct {
	ID            uuid.UUID           `json:"id"`
	TrxNo         string              `json:"trx_no"`
	TrxType       string              `json:"trx_type"`
	TrxDate       time.Time           `json:"trx_date"`
	ReferenceNo   string              `json:"reference_no"`
	ReferenceType string              `json:"reference_type"`
	Purpose       string              `json:"purpose"`
	Endpoint      string              `json:"endpoint"`
	Note          string              `json:"note"`
	CreatedBy     uuid.UUID           `json:"created_by"`
	CreatedAt     time.Time           `json:"created_at"`
	Lines         []StockLineResponse `json:"lines,omitempty"`
}

func ToStockTransactionResponse(st *model.StockTransaction) *StockTransactionResponse {
	resp := &StockTransactionResponse{
		ID:            st.ID,
		TrxNo:         st.TrxNo,
		TrxType:       st.TrxType,
		TrxDate:       st.TrxDate,
		ReferenceNo:   st.ReferenceNo,
		ReferenceType: st.ReferenceType,
		Purpose:       st.Purpose,
		Endpoint:      st.Endpoint,
		Note:          st.Note,
		CreatedBy:     st.CreatedBy,
		CreatedAt:     st.CreatedAt,
	}

	if len(st.Lines) > 0 {
		resp.Lines = make([]StockLineResponse, 0, len(st.Lines))
		for _, line := range st.Lines {
			lineResp := StockLineResponse{
				ID:         line.ID,
				FacilityID: line.FacilityID,
				SKUID:      line.SkuId,
				Qty:        line.Qty,
				UOM:        line.UOM,
				Note:       line.Note,
			}
			if line.Facility != nil {
				lineResp.FacilityName = line.Facility.Name
			}
			if line.SKU != nil {
				lineResp.SKUCode = line.SKU.SKUCode
				lineResp.SKUName = line.SKU.Name
			}
			resp.Lines = append(resp.Lines, lineResp)
		}
	}

	return resp
}

type ListStockTransactionResponse struct {
	Data       []StockTransactionResponse `json:"data"`
	Total      int64                      `json:"total"`
	Page       int                        `json:"page"`
	Limit      int                        `json:"limit"`
	TotalPages int                        `json:"total_pages"`
}

type OnHandStockResponse struct {
	SKUCode           string     `json:"sku_code"`
	SKUName           string     `json:"sku_name"`
	Category          string     `json:"category"`
	Warehouse         string     `json:"warehouse"` // facility_name
	OnHandQty         float64    `json:"on_hand_qty"`
	UnitOfMeasure     string     `json:"unit_of_measure"` // from SKU.Unit
	MinStock          float64    `json:"min_stock"`        // low_stock_threshold
	MaxStock          float64    `json:"max_stock"`        // high_stock_threshold
	Status            string     `json:"status"`
	LastMovement      *time.Time `json:"last_movement,omitempty"` // from last stock transaction
	FacilityID        uuid.UUID  `json:"facility_id,omitempty"`   // for backward compatibility
	SKUID             uuid.UUID  `json:"sku_id,omitempty"`        // for backward compatibility
}

type ListOnHandStockResponse struct {
	Data       []OnHandStockResponse `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
}
