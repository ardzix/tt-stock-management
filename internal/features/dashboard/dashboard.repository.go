package dashboard

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type dashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) DashboardRepository {
	return &dashboardRepository{db: db}
}

func (r *dashboardRepository) GetOverview(ctx context.Context, companyID uuid.UUID) (*DashboardOverviewResponse, error) {
	var overview DashboardOverviewResponse
	today := time.Now().Format("2006-01-02")

	// Total SKUs (count distinct SKUs used by this company through facility_skus or stock_balances)
	r.db.WithContext(ctx).Table("skus s").
		Joins("INNER JOIN facility_skus fs ON fs.sku_id = s.id AND fs.company_id = ? AND fs.deleted_at IS NULL", companyID).
		Where("s.deleted_at IS NULL").
		Distinct("s.id").
		Count(&overview.TotalSKUs)

	// Total On-Hand Quantity
	var totalQty struct {
		Total float64
	}
	r.db.WithContext(ctx).Table("stock_balances").
		Select("COALESCE(SUM(on_hand_qty), 0) as total").
		Where("company_id = ?", companyID).
		Scan(&totalQty)
	overview.TotalOnHandQty = totalQty.Total

	// Active Warehouses (facilities with stock)
	r.db.WithContext(ctx).Table("facilities f").
		Joins("INNER JOIN stock_balances sb ON sb.facility_id = f.id").
		Where("f.company_id = ? AND f.deleted_at IS NULL AND sb.on_hand_qty > 0", companyID).
		Distinct("f.id").
		Count(&overview.ActiveWarehouses)

	// Low Stock Alerts
	r.db.WithContext(ctx).Table("stock_balances sb").
		Joins("LEFT JOIN facility_skus fs ON fs.facility_id = sb.facility_id AND fs.sku_id = sb.sku_id").
		Where("sb.company_id = ? AND sb.on_hand_qty > 0 AND sb.on_hand_qty <= COALESCE(fs.low_stock_threshold, 0)", companyID).
		Count(&overview.LowStockAlerts)

	// Out of stock count
	r.db.WithContext(ctx).Table("stock_balances").
		Where("company_id = ? AND on_hand_qty = 0", companyID).
		Count(&overview.OutOfStockCount)

	// Throughput Overview - Today's transactions count
	r.db.WithContext(ctx).Table("stock_transactions").
		Where("company_id = ? AND trx_date = ? AND trx_type IN ('IN', 'ADJUST_IN')", companyID, today).
		Count(&overview.ThroughputOverview.TodayInbound)

	r.db.WithContext(ctx).Table("stock_transactions").
		Where("company_id = ? AND trx_date = ? AND trx_type IN ('OUT', 'ADJUST_OUT')", companyID, today).
		Count(&overview.ThroughputOverview.TodayOutbound)

	r.db.WithContext(ctx).Table("stock_transactions").
		Where("company_id = ? AND trx_date = ? AND trx_type LIKE 'ADJUST%'", companyID, today).
		Count(&overview.ThroughputOverview.TodayAdjustment)

	// Throughput Overview - Today's quantities
	var todayQty struct {
		InboundQty    float64
		OutboundQty   float64
		AdjustmentQty float64
	}
	r.db.WithContext(ctx).Table("stock_transactions st").
		Select(`
			COALESCE(SUM(CASE WHEN st.trx_type IN ('IN', 'ADJUST_IN') THEN stl.qty ELSE 0 END), 0) as inbound_qty,
			COALESCE(SUM(CASE WHEN st.trx_type IN ('OUT', 'ADJUST_OUT') THEN stl.qty ELSE 0 END), 0) as outbound_qty,
			COALESCE(SUM(CASE WHEN st.trx_type LIKE 'ADJUST%' THEN stl.qty ELSE 0 END), 0) as adjustment_qty
		`).
		Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = st.id").
		Where("st.company_id = ? AND st.trx_date = ?", companyID, today).
		Scan(&todayQty)
	overview.ThroughputOverview.InboundQty = todayQty.InboundQty
	overview.ThroughputOverview.OutboundQty = todayQty.OutboundQty
	overview.ThroughputOverview.AdjustmentQty = todayQty.AdjustmentQty

	// Legacy fields for backward compatibility
	overview.TotalFacilities = overview.ActiveWarehouses
	overview.LowStockCount = overview.LowStockAlerts
	overview.TodayInboundCount = overview.ThroughputOverview.TodayInbound
	overview.TodayOutboundCount = overview.ThroughputOverview.TodayOutbound
	overview.TodayAdjustmentCount = overview.ThroughputOverview.TodayAdjustment

	return &overview, nil
}

// GetOverviewByFacility returns dashboard overview filtered by a specific facility
func (r *dashboardRepository) GetOverviewByFacility(ctx context.Context, companyID uuid.UUID, facilityID uuid.UUID) (*DashboardOverviewResponse, error) {
	var overview DashboardOverviewResponse
	today := time.Now().Format("2006-01-02")

	// Total SKUs for this facility (distinct SKUs that have facility_sku assignment in this facility)
	r.db.WithContext(ctx).Table("skus s").
		Joins("INNER JOIN facility_skus fs ON fs.sku_id = s.id AND fs.company_id = ? AND fs.facility_id = ? AND fs.deleted_at IS NULL", companyID, facilityID).
		Where("s.deleted_at IS NULL").
		Distinct("s.id").
		Count(&overview.TotalSKUs)

	// Total On-Hand Quantity for this facility
	var totalQty struct {
		Total float64
	}
	r.db.WithContext(ctx).Table("stock_balances").
		Select("COALESCE(SUM(on_hand_qty), 0) as total").
		Where("company_id = ? AND facility_id = ?", companyID, facilityID).
		Scan(&totalQty)
	overview.TotalOnHandQty = totalQty.Total

	// Active Warehouses (this facility only, either 0 or 1)
	r.db.WithContext(ctx).Table("facilities f").
		Joins("INNER JOIN stock_balances sb ON sb.facility_id = f.id").
		Where("f.company_id = ? AND f.id = ? AND f.deleted_at IS NULL AND sb.on_hand_qty > 0", companyID, facilityID).
		Distinct("f.id").
		Count(&overview.ActiveWarehouses)

	// Low Stock Alerts for this facility
	r.db.WithContext(ctx).Table("stock_balances sb").
		Joins("LEFT JOIN facility_skus fs ON fs.facility_id = sb.facility_id AND fs.sku_id = sb.sku_id").
		Where("sb.company_id = ? AND sb.facility_id = ? AND sb.on_hand_qty > 0 AND sb.on_hand_qty <= COALESCE(fs.low_stock_threshold, 0)", companyID, facilityID).
		Count(&overview.LowStockAlerts)

	// Out of stock count for this facility
	r.db.WithContext(ctx).Table("stock_balances").
		Where("company_id = ? AND facility_id = ? AND on_hand_qty = 0", companyID, facilityID).
		Count(&overview.OutOfStockCount)

	// Throughput Overview - Today's transactions count for this facility
	// We join transaction lines to filter by facility_id
	r.db.WithContext(ctx).Table("stock_transactions st").
		Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = st.id").
		Where("st.company_id = ? AND stl.facility_id = ? AND st.trx_date = ? AND st.trx_type IN ('IN', 'ADJUST_IN')", companyID, facilityID, today).
		Distinct("st.id").
		Count(&overview.ThroughputOverview.TodayInbound)

	r.db.WithContext(ctx).Table("stock_transactions st").
		Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = st.id").
		Where("st.company_id = ? AND stl.facility_id = ? AND st.trx_date = ? AND st.trx_type IN ('OUT', 'ADJUST_OUT')", companyID, facilityID, today).
		Distinct("st.id").
		Count(&overview.ThroughputOverview.TodayOutbound)

	r.db.WithContext(ctx).Table("stock_transactions st").
		Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = st.id").
		Where("st.company_id = ? AND stl.facility_id = ? AND st.trx_date = ? AND st.trx_type LIKE 'ADJUST%'", companyID, facilityID, today).
		Distinct("st.id").
		Count(&overview.ThroughputOverview.TodayAdjustment)

	// Throughput Overview - Today's quantities (per facility)
	var todayQty struct {
		InboundQty    float64
		OutboundQty   float64
		AdjustmentQty float64
	}
	r.db.WithContext(ctx).Table("stock_transactions st").
		Select(`
			COALESCE(SUM(CASE WHEN st.trx_type IN ('IN', 'ADJUST_IN') THEN stl.qty ELSE 0 END), 0) as inbound_qty,
			COALESCE(SUM(CASE WHEN st.trx_type IN ('OUT', 'ADJUST_OUT') THEN stl.qty ELSE 0 END), 0) as outbound_qty,
			COALESCE(SUM(CASE WHEN st.trx_type LIKE 'ADJUST%' THEN stl.qty ELSE 0 END), 0) as adjustment_qty
		`).
		Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = st.id").
		Where("st.company_id = ? AND stl.facility_id = ? AND st.trx_date = ?", companyID, facilityID, today).
		Scan(&todayQty)
	overview.ThroughputOverview.InboundQty = todayQty.InboundQty
	overview.ThroughputOverview.OutboundQty = todayQty.OutboundQty
	overview.ThroughputOverview.AdjustmentQty = todayQty.AdjustmentQty

	// Legacy fields for backward compatibility
	overview.TotalFacilities = overview.ActiveWarehouses
	overview.LowStockCount = overview.LowStockAlerts
	overview.TodayInboundCount = overview.ThroughputOverview.TodayInbound
	overview.TodayOutboundCount = overview.ThroughputOverview.TodayOutbound
	overview.TodayAdjustmentCount = overview.ThroughputOverview.TodayAdjustment

	return &overview, nil
}

func (r *dashboardRepository) GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error) {
	// Initialize as empty slice so JSON encoding returns [] instead of null when no data
	movements := make([]StockMovementResponse, 0)

	query := `
		SELECT 
			DATE(trx_date) as date,
			SUM(CASE WHEN trx_type IN ('IN', 'ADJUST_IN') THEN stl.qty ELSE 0 END) as inbound_qty,
			SUM(CASE WHEN trx_type IN ('OUT', 'ADJUST_OUT') THEN stl.qty ELSE 0 END) as outbound_qty,
			SUM(CASE WHEN trx_type LIKE 'ADJUST%' THEN stl.qty ELSE 0 END) as adjustment_qty
		FROM stock_transactions st
		JOIN stock_transaction_lines stl ON stl.transaction_id = st.id
		WHERE st.company_id = ?
		AND st.trx_date >= ?
		GROUP BY DATE(trx_date)
		ORDER BY date DESC
	`

	dateFrom := time.Now().AddDate(0, 0, -days)
	err := r.db.WithContext(ctx).Raw(query, companyID, dateFrom).Scan(&movements).Error
	return movements, err
}

func (r *dashboardRepository) GetTopProducts(ctx context.Context, companyID uuid.UUID, trxType string, limit int) ([]TopProductResponse, error) {
	var products []TopProductResponse

	query := `
		SELECT 
			stl.sku_id,
			s.sku_code,
			s.name as sku_name,
			SUM(stl.qty) as total_qty,
			COUNT(DISTINCT st.id) as trx_count
		FROM stock_transaction_lines stl
		JOIN stock_transactions st ON st.id = stl.transaction_id
		JOIN skus s ON s.id = stl.sku_id AND s.deleted_at IS NULL
		WHERE st.company_id = ?
		AND st.trx_type = ?
		AND st.deleted_at IS NULL
		GROUP BY stl.sku_id, s.sku_code, s.name
		ORDER BY total_qty DESC
		LIMIT ?
	`

	err := r.db.WithContext(ctx).Raw(query, companyID, trxType, limit).Scan(&products).Error

	return products, err
}

func (r *dashboardRepository) GetFacilityStock(ctx context.Context, companyID uuid.UUID) ([]FacilityStockResponse, error) {
	var facilities []FacilityStockResponse

	query := `
		SELECT 
			sb.facility_id,
			f.name as facility_name,
			COUNT(DISTINCT sb.sku_id) as total_skus,
			SUM(sb.on_hand_qty) as total_qty,
			COUNT(CASE WHEN sb.on_hand_qty > 0 AND sb.on_hand_qty <= COALESCE(fs.low_stock_threshold, 0) THEN 1 END) as low_stock_count
		FROM stock_balances sb
		JOIN facilities f ON f.id = sb.facility_id
		LEFT JOIN facility_skus fs ON fs.facility_id = sb.facility_id AND fs.sku_id = sb.sku_id
		WHERE sb.company_id = ?
		GROUP BY sb.facility_id, f.name
		ORDER BY total_qty DESC
	`

	err := r.db.WithContext(ctx).Raw(query, companyID).Scan(&facilities).Error

	return facilities, err
}

func (r *dashboardRepository) GetStockDistribution(ctx context.Context, companyID uuid.UUID) (*StockDistributionResponse, error) {
	var distribution StockDistributionResponse
	
	// Get all facilities with their stock
	facilities, err := r.GetFacilityStock(ctx, companyID)
	if err != nil {
		return nil, err
	}

	// Calculate total quantity
	var totalQty float64
	for _, f := range facilities {
		totalQty += f.TotalQty
	}

	// Calculate percentage for each facility
	for i := range facilities {
		if totalQty > 0 {
			facilities[i].Percentage = (facilities[i].TotalQty / totalQty) * 100
		}
	}

	distribution.Warehouses = facilities
	distribution.TotalQty = totalQty

	return &distribution, nil
}

func (r *dashboardRepository) GetTopMovingSKUs(ctx context.Context, companyID uuid.UUID, days int, limit int) ([]TopMovingSKUResponse, error) {
	var topSKUs []TopMovingSKUResponse

	dateFrom := time.Now().AddDate(0, 0, -days)

	// Use subquery to calculate net_movement first, then order by it
	query := `
		SELECT 
			sku_code,
			sku_name,
			category,
			total_in_qty,
			total_out_qty,
			net_movement,
			trx_count,
			on_hand_qty
		FROM (
			SELECT 
				s.sku_code,
				s.name as sku_name,
				COALESCE(s.category, '') as category,
				COALESCE(SUM(CASE WHEN st.trx_type IN ('IN', 'ADJUST_IN') THEN stl.qty ELSE 0 END), 0) as total_in_qty,
				COALESCE(SUM(CASE WHEN st.trx_type IN ('OUT', 'ADJUST_OUT') THEN stl.qty ELSE 0 END), 0) as total_out_qty,
				COALESCE(SUM(CASE WHEN st.trx_type IN ('IN', 'ADJUST_IN') THEN stl.qty ELSE 0 END), 0) - 
				COALESCE(SUM(CASE WHEN st.trx_type IN ('OUT', 'ADJUST_OUT') THEN stl.qty ELSE 0 END), 0) as net_movement,
				COUNT(DISTINCT st.id) as trx_count,
				COALESCE((
					SELECT SUM(sb.on_hand_qty)
					FROM stock_balances sb
					WHERE sb.sku_id = s.id AND sb.company_id = ?
				), 0) as on_hand_qty
			FROM stock_transaction_lines stl
			JOIN stock_transactions st ON st.id = stl.transaction_id
			JOIN skus s ON s.id = stl.sku_id AND s.deleted_at IS NULL
			WHERE st.company_id = ?
				AND st.trx_date >= ?
				AND st.deleted_at IS NULL
			GROUP BY s.id, s.sku_code, s.name, s.category
		) as sku_movements
		ORDER BY ABS(net_movement) DESC
		LIMIT ?
	`

	err := r.db.WithContext(ctx).Raw(query, companyID, companyID, dateFrom, limit).Scan(&topSKUs).Error

	return topSKUs, err
}
