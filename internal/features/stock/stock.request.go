package stock

import "time"

type StockLineRequest struct {
	FacilityID string  `json:"facility_id" validate:"required,uuid"`
	SKUID      string  `json:"sku_id" validate:"required,uuid"`
	Qty        float64 `json:"qty" validate:"required,gt=0"`
	UOM        string  `json:"uom" validate:"required,max=50"`
	Note       string  `json:"note"`
}

type CreateStockTransactionRequest struct {
	TrxType       string             `json:"trx_type" validate:"required,oneof=IN OUT ADJUST_IN ADJUST_OUT"`
	TrxDate       time.Time          `json:"trx_date" validate:"required"`
	ReferenceNo   string             `json:"reference_no"`
	ReferenceType string             `json:"reference_type"`
	Note          string             `json:"note"`
	Lines         []StockLineRequest `json:"lines" validate:"required,min=1,dive"`
}

type ListStockTransactionRequest struct {
	TrxType    string `query:"trx_type"`
	DateFrom   string `query:"date_from"`
	DateTo     string `query:"date_to"`
	FacilityID string `query:"facility_id"`
	SKUID      string `query:"sku_id"`
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

type OnHandStockRequest struct {
	FacilityID string `query:"facility_id"`
	SKUID      string `query:"sku_id"`
	Status     string `query:"status"`
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}
