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

	// Total facilities
	r.db.WithContext(ctx).Table("facilities").
		Where("company_id = ? AND deleted_at IS NULL", companyID).
		Count(&overview.TotalFacilities)

	// Total SKUs
	r.db.WithContext(ctx).Table("skus").
		Where("deleted_at IS NULL").
		Count(&overview.TotalSKUs)

	// Low stock count
	r.db.WithContext(ctx).Table("stock_balances sb").
		Joins("LEFT JOIN facility_skus fs ON fs.facility_id = sb.facility_id AND fs.sku_id = sb.sku_id").
		Where("sb.company_id = ? AND sb.on_hand_qty > 0 AND sb.on_hand_qty <= COALESCE(fs.low_stock_threshold, 0)", companyID).
		Count(&overview.LowStockCount)

	// Out of stock count
	r.db.WithContext(ctx).Table("stock_balances").
		Where("company_id = ? AND on_hand_qty = 0", companyID).
		Count(&overview.OutOfStockCount)

	// Today's transactions
	r.db.WithContext(ctx).Table("stock_transactions").
		Where("company_id = ? AND trx_date = ? AND trx_type IN ('IN', 'ADJUST_IN')", companyID, today).
		Count(&overview.TodayInboundCount)

	r.db.WithContext(ctx).Table("stock_transactions").
		Where("company_id = ? AND trx_date = ? AND trx_type IN ('OUT', 'ADJUST_OUT')", companyID, today).
		Count(&overview.TodayOutboundCount)

	r.db.WithContext(ctx).Table("stock_transactions").
		Where("company_id = ? AND trx_date = ? AND trx_type LIKE 'ADJUST%'", companyID, today).
		Count(&overview.TodayAdjustmentCount)

	return &overview, nil
}

func (r *dashboardRepository) GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error) {
	var movements []StockMovementResponse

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
		JOIN skus s ON s.id = stl.sku_id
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
