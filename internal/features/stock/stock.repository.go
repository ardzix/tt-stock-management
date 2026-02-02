package stock

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type stockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{db: db}
}

// AdjustmentRow is internal DTO for adjustment listing
// Using string for UUID fields to avoid GORM scan issues, then parse in service
type AdjustmentRow struct {
	TransactionID  string    `gorm:"column:transaction_id"`
	TrxNo          string    `gorm:"column:trx_no"`
	CompanyID      string    `gorm:"column:company_id"`
	CompanyName    string    `gorm:"column:company_name"`
	TrxType        string    `gorm:"column:trx_type"`
	TrxDate        time.Time `gorm:"column:trx_date"`
	Qty            float64   `gorm:"column:qty"`
	Note           string    `gorm:"column:note"`
	FacilityID     string    `gorm:"column:facility_id"`
	FacilityName   string    `gorm:"column:facility_name"`
	SKUID          string    `gorm:"column:sku_id"`
	SKUName        string    `gorm:"column:sku_name"`
	UserID         string    `gorm:"column:user_id"`
	UserEmail      string    `gorm:"column:user_email"`
	UserFirstName  string    `gorm:"column:user_first_name"`
	UserLastName   string    `gorm:"column:user_last_name"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (r *stockRepository) BeginTx(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Begin()
}

func (r *stockRepository) CreateTransaction(ctx context.Context, tx *gorm.DB, st *model.StockTransaction, lines []model.StockTransactionLine) error {
	if err := tx.Create(st).Error; err != nil {
		return err
	}

	for i := range lines {
		lines[i].TransactionID = st.ID
	}

	return tx.Create(&lines).Error
}

func (r *stockRepository) FindTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.StockTransaction, error) {
	var st model.StockTransaction
	query := r.db.WithContext(ctx).
		Preload("Lines.Facility").
		Preload("Lines.SKU").
		Preload("Vehicle").
		Where("id = ?", id)
	
	// If companyID is not nil, filter by company (for company users)
	// If companyID is uuid.Nil, skip company filter (for superadmin)
	if companyID != uuid.Nil {
		query = query.Where("company_id = ?", companyID)
	}
	
	err := query.First(&st).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &st, nil
}

func (r *stockRepository) FindByTrxNo(ctx context.Context, trxNo string, companyID uuid.UUID) (*model.StockTransaction, error) {
	var st model.StockTransaction
	err := r.db.WithContext(ctx).Where("trx_no = ? AND company_id = ?", trxNo, companyID).First(&st).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &st, nil
}

func (r *stockRepository) FindByIdempotencyKey(ctx context.Context, key string, companyID uuid.UUID) (*model.StockTransaction, error) {
	var st model.StockTransaction
	err := r.db.WithContext(ctx).
		Preload("Lines.Facility").
		Preload("Lines.SKU").
		Preload("Vehicle").
		Where("idempotency_key = ? AND company_id = ?", key, companyID).
		First(&st).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &st, nil
}

func (r *stockRepository) ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) ([]model.StockTransaction, int64, error) {
	var transactions []model.StockTransaction
	var total int64

	query := r.db.WithContext(ctx).Model(&model.StockTransaction{}).
		Where("company_id = ? AND deleted_at IS NULL", companyID)

	if req.TrxType != "" {
		query = query.Where("trx_type = ?", req.TrxType)
	}

	if req.DateFrom != "" {
		query = query.Where("trx_date >= ?", req.DateFrom)
	}

	if req.DateTo != "" {
		query = query.Where("trx_date <= ?", req.DateTo)
	}

	// Apply facility/SKU filters using subquery to avoid duplicate rows and DISTINCT/ORDER BY issues
	if req.FacilityID != "" || req.SKUID != "" {
		sub := r.db.WithContext(ctx).
			Table("stock_transaction_lines stl").
			Select("DISTINCT stl.transaction_id").
			Joins("JOIN stock_transactions st ON st.id = stl.transaction_id").
			Where("st.company_id = ?", companyID)

		if req.FacilityID != "" {
			if facilityID, err := uuid.Parse(req.FacilityID); err == nil {
				sub = sub.Where("stl.facility_id = ?", facilityID)
			}
		}

		if req.SKUID != "" {
			if skuID, err := uuid.Parse(req.SKUID); err == nil {
				sub = sub.Where("stl.sku_id = ?", skuID)
			}
		}

		query = query.Where("id IN (?)", sub)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit

	// Reuse the same filtered query for fetching data
	err := query.
		Preload("Lines.Facility").
		Preload("Lines.SKU").
		Preload("CreatedByUser").
		Offset(offset).Limit(req.Limit).
		Order("stock_transactions.trx_date DESC, stock_transactions.created_at DESC").
		Find(&transactions).Error

	return transactions, total, err
}

func (r *stockRepository) GetOrCreateBalance(ctx context.Context, tx *gorm.DB, companyID, facilityID, skuID uuid.UUID) (*model.StockBalance, error) {
	var balance model.StockBalance

	// Use raw SQL for row locking (FOR UPDATE)
	err := tx.Raw("SELECT * FROM stock_balances WHERE company_id = ? AND facility_id = ? AND sku_id = ? FOR UPDATE",
		companyID, facilityID, skuID).Scan(&balance).Error

	if err != nil || balance.ID == uuid.Nil {
		// Record not found, create new
		balance = model.StockBalance{
			CompanyID:  companyID,
			FacilityID: facilityID,
			SkuId:      skuID,
			OnHandQty:  0,
		}
		if err := tx.Create(&balance).Error; err != nil {
			return nil, err
		}
		return &balance, nil
	}

	return &balance, nil
}

func (r *stockRepository) UpdateBalance(ctx context.Context, tx *gorm.DB, balance *model.StockBalance) error {
	balance.UpdatedAt = time.Now()
	return tx.Save(balance).Error
}

// Temporary struct for query result with facility fields
type onHandStockQueryResult struct {
	SKUCode       string     `gorm:"column:sku_code"`
	SKUName       string     `gorm:"column:sku_name"`
	Category      string     `gorm:"column:category"`
	Warehouse     string     `gorm:"column:warehouse"`
	OnHandQty     float64    `gorm:"column:on_hand_qty"`
	UnitOfMeasure string     `gorm:"column:unit_of_measure"`
	MinStock      float64    `gorm:"column:min_stock"`
	MaxStock      float64    `gorm:"column:max_stock"`
	Status        string     `gorm:"column:status"`
	LastMovement  *time.Time `gorm:"column:last_movement"`
	FacilityID    uuid.UUID  `gorm:"column:facility_id"`
	FacilityName  string     `gorm:"column:facility_name"`
	FacilitySKUID uuid.UUID  `gorm:"column:facility_sku_id"`
	SKUID         uuid.UUID  `gorm:"column:sku_id"`
}

func (r *stockRepository) ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) ([]OnHandStockResponse, int64, error) {
	var queryResults []onHandStockQueryResult
	var total int64

	// Driver table: facility_skus. LEFT JOIN stock_balances so every registered facility+sku appears.
	// Facility SKUs with no stock_balance (e.g. newly created, no transaction yet) appear with on_hand_qty 0 and status 'out_of_stock'.
	baseQuery := `
		SELECT 
			skus.sku_code,
			skus.name as sku_name,
			COALESCE(skus.category, '') as category,
			facilities.name as warehouse,
			COALESCE(sb.on_hand_qty, 0) as on_hand_qty,
			skus.unit as unit_of_measure,
			COALESCE(facility_skus.low_stock_threshold, 0) as min_stock,
			COALESCE(facility_skus.high_stock_threshold, 0) as max_stock,
			CASE 
				WHEN COALESCE(sb.on_hand_qty, 0) = 0 THEN 'out_of_stock'
				WHEN COALESCE(sb.on_hand_qty, 0) > 0 
					AND COALESCE(facility_skus.low_stock_threshold, 0) > 0 
					AND COALESCE(sb.on_hand_qty, 0) <= COALESCE(facility_skus.low_stock_threshold, 0) THEN 'low'
				WHEN COALESCE(facility_skus.high_stock_threshold, 0) > 0 
					AND COALESCE(sb.on_hand_qty, 0) > COALESCE(facility_skus.high_stock_threshold, 0) THEN 'overstock'
				ELSE 'optimal'
			END as status,
			(
				SELECT MAX(st.trx_date)
				FROM stock_transactions st
				INNER JOIN stock_transaction_lines stl ON stl.transaction_id = st.id
				WHERE st.company_id = facility_skus.company_id
					AND stl.facility_id = facility_skus.facility_id
					AND stl.sku_id = facility_skus.sku_id
			) as last_movement,
			facility_skus.facility_id,
			facilities.name as facility_name,
			facility_skus.id as facility_sku_id,
			facility_skus.sku_id,
			COALESCE(sb.updated_at, facility_skus.updated_at) as updated_at
		FROM facility_skus
		JOIN facilities ON facilities.id = facility_skus.facility_id AND facilities.deleted_at IS NULL AND facilities.company_id = $1
		JOIN skus ON skus.id = facility_skus.sku_id AND skus.deleted_at IS NULL
		LEFT JOIN stock_balances sb ON sb.facility_id = facility_skus.facility_id AND sb.sku_id = facility_skus.sku_id AND sb.company_id = facility_skus.company_id
		WHERE facility_skus.company_id = $1 AND facility_skus.deleted_at IS NULL
	`

	args := []interface{}{companyID}
	argIndex := 2

	// Apply filters
	if req.FacilityID != "" {
		facilityID, _ := uuid.Parse(req.FacilityID)
		baseQuery += fmt.Sprintf(" AND facility_skus.facility_id = $%d", argIndex)
		args = append(args, facilityID)
		argIndex++
	}

	if req.SKUID != "" {
		skuID, _ := uuid.Parse(req.SKUID)
		baseQuery += fmt.Sprintf(" AND facility_skus.sku_id = $%d", argIndex)
		args = append(args, skuID)
		argIndex++
	}

	// Build WHERE clause for status filter (one or more, comma-separated)
	statusWhere := ""
	if req.Status != "" {
		parts := strings.Split(req.Status, ",")
		var statuses []string
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				statuses = append(statuses, s)
			}
		}
		if len(statuses) > 0 {
			placeholders := make([]string, len(statuses))
			for i := range statuses {
				placeholders[i] = fmt.Sprintf("$%d", argIndex+i)
				args = append(args, statuses[i])
			}
			argIndex += len(statuses)
			statusWhere = " WHERE status IN (" + strings.Join(placeholders, ",") + ")"
		}
	}

	// Count query using subquery
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM (%s) as stock_data%s", baseQuery, statusWhere)
	if err := r.db.WithContext(ctx).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit

	// Main query with pagination
	mainSQL := fmt.Sprintf("SELECT * FROM (%s) as stock_data%s ORDER BY stock_data.updated_at DESC LIMIT $%d OFFSET $%d", 
		baseQuery, statusWhere, argIndex, argIndex+1)
	args = append(args, req.Limit, offset)
	
	err := r.db.WithContext(ctx).Raw(mainSQL, args...).Scan(&queryResults).Error
	if err != nil {
		return nil, 0, err
	}

	// Convert query results to response format
	results := make([]OnHandStockResponse, 0, len(queryResults))
	for _, qr := range queryResults {
		result := OnHandStockResponse{
			SKUCode:       qr.SKUCode,
			SKUName:       qr.SKUName,
			Category:      qr.Category,
			Warehouse:     qr.Warehouse,
			OnHandQty:     qr.OnHandQty,
			UnitOfMeasure: qr.UnitOfMeasure,
			MinStock:      qr.MinStock,
			MaxStock:      qr.MaxStock,
			Status:        qr.Status,
			LastMovement:  qr.LastMovement,
			FacilityID:    qr.FacilityID,
			FacilityName:  qr.FacilityName,
			FacilitySKUID: qr.FacilitySKUID,
			SKUID:         qr.SKUID,
		}

		results = append(results, result)
	}

	return results, total, nil
}

func (r *stockRepository) ListAdjustments(ctx context.Context, companyID uuid.UUID, req *ListStockAdjustmentRequest, facilityID uuid.UUID, skuID uuid.UUID, facilitySKUID uuid.UUID) ([]AdjustmentRow, int64, error) {
	var rows []AdjustmentRow
	var total int64

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit

	base := r.db.WithContext(ctx).
		Table("stock_transactions st").
		Select(`
			st.id as transaction_id,
			st.trx_no,
			st.company_id as company_id,
			COALESCE(c.name, '') as company_name,
			st.trx_type,
			st.trx_date,
			stl.qty,
			stl.note,
			stl.facility_id,
			f.name as facility_name,
			stl.sku_id as sku_id,
			s.name as sku_name,
			u.id as user_id,
			u.email as user_email,
			u.first_name as user_first_name,
			u.last_name as user_last_name,
			st.created_at
		`).
		Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = st.id").
		Joins("JOIN facilities f ON f.id = stl.facility_id").
		Joins("JOIN skus s ON s.id = stl.sku_id AND s.deleted_at IS NULL").
		Joins("JOIN users u ON u.id = st.created_by").
		Joins("LEFT JOIN companies c ON c.id = st.company_id AND c.deleted_at IS NULL").
		Where("st.trx_type IN (?)", []string{model.TrxTypeAdjustIn, model.TrxTypeAdjustOut})

	// Filter by company if provided (for company-level endpoint)
	if companyID != uuid.Nil {
		base = base.Where("st.company_id = ?", companyID)
	}

	// Optional filter by facility (independent from facility_sku)
	if facilityID != uuid.Nil {
		base = base.Where("stl.facility_id = ?", facilityID)
	}

	// Filter by specific facility_sku if provided
	if facilitySKUID != uuid.Nil {
		// Get facility_id and sku_id from facility_sku to filter transaction lines
		type facilitySKUInfo struct {
			FacilityID uuid.UUID `gorm:"column:facility_id"`
			SkuID      uuid.UUID `gorm:"column:sku_id"`
		}
		var info facilitySKUInfo
		err := r.db.WithContext(ctx).Raw(`
			SELECT facility_id, sku_id 
			FROM facility_skus 
			WHERE id = ?
		`, facilitySKUID).Scan(&info).Error
		if err == nil && info.FacilityID != uuid.Nil {
			base = base.Where("stl.facility_id = ? AND stl.sku_id = ?", info.FacilityID, info.SkuID)
		}
	}

	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Use explicit column selection to ensure proper scanning
	err := base.
		Order("st.trx_date DESC, st.created_at DESC").
		Offset(offset).
		Limit(req.Limit).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	
	// Debug: verify that SKUID is being scanned correctly
	// If SKUName is populated but SKUID is zero, there's a scanning issue

	return rows, total, nil
}

func (r *stockRepository) CreateAttachments(ctx context.Context, attachments []model.StockTransactionAttachment) error {
	if len(attachments) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&attachments).Error
}

func (r *stockRepository) ListAttachmentsByTransactionID(ctx context.Context, transactionID uuid.UUID, companyID uuid.UUID) ([]model.StockTransactionAttachment, error) {
	var attachments []model.StockTransactionAttachment
	// Ensure transaction belongs to company to avoid leaking data across tenants
	query := r.db.WithContext(ctx).
		Table("stock_transaction_attachments a").
		Select("a.*").
		Joins("JOIN stock_transactions st ON st.id = a.transaction_id").
		Where("a.transaction_id = ? AND st.deleted_at IS NULL", transactionID)
	if companyID != uuid.Nil {
		query = query.Where("st.company_id = ?", companyID)
	}
	if err := query.Order("a.created_at ASC").Scan(&attachments).Error; err != nil {
		return nil, err
	}
	return attachments, nil
}

func (r *stockRepository) FindAttachmentByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.StockTransactionAttachment, error) {
	var attachment model.StockTransactionAttachment
	query := r.db.WithContext(ctx).
		Table("stock_transaction_attachments a").
		Select("a.*").
		Joins("JOIN stock_transactions st ON st.id = a.transaction_id").
		Where("a.id = ? AND st.deleted_at IS NULL", id)
	if companyID != uuid.Nil {
		query = query.Where("st.company_id = ?", companyID)
	}
	if err := query.First(&attachment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &attachment, nil
}