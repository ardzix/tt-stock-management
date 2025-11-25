package dashboard

type DashboardOverviewResponse struct {
	// Core Metrics
	TotalSKUs           int64   `json:"total_skus"`             // Total SKU
	TotalOnHandQty      float64 `json:"total_on_hand_quantity"` // Total On-Hand Quantity
	ActiveWarehouses    int64   `json:"active_warehouses"`      // Active warehouses (facilities)
	LowStockAlerts      int64   `json:"low_stock_alerts"`       // Low Stock Alerts
	OutOfStockCount     int64   `json:"out_of_stock_count"`
	
	// Throughput Overview (Today's Activity)
	ThroughputOverview ThroughputOverview `json:"throughput_overview"`
	
	// Legacy fields (kept for backward compatibility)
	TotalFacilities      int64   `json:"total_facilities,omitempty"`
	TotalStockValue      float64 `json:"total_stock_value,omitempty"`
	LowStockCount        int64   `json:"low_stock_count,omitempty"`
	TodayInboundCount    int64   `json:"today_inbound_count,omitempty"`
	TodayOutboundCount   int64   `json:"today_outbound_count,omitempty"`
	TodayAdjustmentCount int64   `json:"today_adjustment_count,omitempty"`
}

type ThroughputOverview struct {
	TodayInbound    int64   `json:"today_inbound"`     // Today's inbound transactions count
	TodayOutbound   int64   `json:"today_outbound"`    // Today's outbound transactions count
	TodayAdjustment int64   `json:"today_adjustment"`  // Today's adjustment transactions count
	InboundQty      float64 `json:"inbound_qty"`       // Today's total inbound quantity
	OutboundQty     float64 `json:"outbound_qty"`      // Today's total outbound quantity
	AdjustmentQty   float64 `json:"adjustment_qty"`    // Today's total adjustment quantity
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
	FacilityName  string  `json:"facility_name"` // Warehouse name
	TotalSKUs     int64   `json:"total_skus"`
	TotalQty      float64 `json:"total_qty"`      // Stock quantity in this warehouse
	LowStockCount int64   `json:"low_stock_count"`
	Percentage    float64 `json:"percentage"`     // Percentage of total stock
}

// StockDistributionResponse represents stock distribution per warehouse
type StockDistributionResponse struct {
	Warehouses []FacilityStockResponse `json:"warehouses"`
	TotalQty   float64                 `json:"total_qty"`
}

// TopMovingSKUResponse represents top moving SKUs
type TopMovingSKUResponse struct {
	SKUCode      string  `json:"sku_code"`
	SKUName      string  `json:"sku_name"`
	Category     string  `json:"category"`
	TotalInQty   float64 `json:"total_in_qty"`   // Total inbound quantity
	TotalOutQty  float64 `json:"total_out_qty"`  // Total outbound quantity
	NetMovement  float64 `json:"net_movement"`   // Net movement (in - out)
	TrxCount     int64   `json:"trx_count"`      // Transaction count
	OnHandQty    float64 `json:"on_hand_qty"`    // Current stock on hand
}
