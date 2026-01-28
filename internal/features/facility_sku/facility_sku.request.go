package facility_sku

type AssignSKURequest struct {
	SKUID              string  `json:"sku_id" validate:"required,uuid"`
	Description        string  `json:"description"`
	LowStockThreshold  float64 `json:"low_stock_threshold" validate:"gte=0"`
	HighStockThreshold float64 `json:"high_stock_threshold" validate:"gte=0"`
}

type UpdateThresholdRequest struct {
	Description        string  `json:"description"`
	LowStockThreshold  float64 `json:"low_stock_threshold" validate:"gte=0"`
	HighStockThreshold float64 `json:"high_stock_threshold" validate:"gte=0"`
	Status             string  `json:"status" validate:"required,oneof=active inactive"`
}

type ListFacilitySKURequest struct {
	Search string `query:"search"`
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
}
