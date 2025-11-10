package dashboard

type DashboardOverviewResponse struct {
	TotalFacilities      int64   `json:"total_facilities"`
	TotalSKUs            int64   `json:"total_skus"`
	TotalStockValue      float64 `json:"total_stock_value"`
	LowStockCount        int64   `json:"low_stock_count"`
	OutOfStockCount      int64   `json:"out_of_stock_count"`
	TodayInboundCount    int64   `json:"today_inbound_count"`
	TodayOutboundCount   int64   `json:"today_outbound_count"`
	TodayAdjustmentCount int64   `json:"today_adjustment_count"`
}

type StockMovementResponse struct {
	Date          string  `json:"date"`
	InboundQty    float64 `json:"inbound_qty"`
	OutboundQty   float64 `json:"outbound_qty"`
	AdjustmentQty float64 `json:"adjustment_qty"`
}

type TopProductResponse struct {
	SKUID    string  `json:"sku_id"`
	SKUCode  string  `json:"sku_code"`
	SKUName  string  `json:"sku_name"`
	TotalQty float64 `json:"total_qty"`
	TrxCount int64   `json:"trx_count"`
}

type FacilityStockResponse struct {
	FacilityID    string  `json:"facility_id"`
	FacilityName  string  `json:"facility_name"`
	TotalSKUs     int64   `json:"total_skus"`
	TotalQty      float64 `json:"total_qty"`
	LowStockCount int64   `json:"low_stock_count"`
}
