package facility_sku

type AssignSKURequest struct {
	SKUID             string  `json:"sku_id" validate:"required,uuid"`
	LowStockThreshold float64 `json:"low_stock_threshold" validate:"gte=0"`
}

type UpdateThresholdRequest struct {
	LowStockThreshold float64 `json:"low_stock_threshold" validate:"gte=0"`
	Status            string  `json:"status" validate:"required,oneof=active inactive"`
}
