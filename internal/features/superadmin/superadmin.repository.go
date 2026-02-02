package superadmin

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

type superadminRepository struct {
	db *gorm.DB
}

func NewSuperadminRepository(db *gorm.DB) SuperadminRepository {
	return &superadminRepository{db: db}
}

// User management
func (r *superadminRepository) ListAllUsers(ctx context.Context, req *ListUsersRequest) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	query := r.db.WithContext(ctx).Model(&model.User{}).
		Where("users.deleted_at IS NULL")

	var companyID uuid.UUID
	hasCompanyFilter := false

	// Filter by company_id if provided
	if req.CompanyID != "" {
		var err error
		companyID, err = uuid.Parse(req.CompanyID)
		if err != nil {
			return nil, 0, err
		}
		hasCompanyFilter = true
		query = query.
			Joins("INNER JOIN user_companies ON user_companies.user_id = users.id").
			Where("user_companies.company_id = ? AND user_companies.deleted_at IS NULL", companyID).
			Group("users.id")
	}

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("users.email ILIKE ? OR users.first_name ILIKE ? OR users.last_name ILIKE ?", searchPattern, searchPattern, searchPattern)
	}

	// For count, we need to handle Group differently
	if hasCompanyFilter {
		// Use subquery to count distinct users when Group is used
		countQuery := r.db.WithContext(ctx).Model(&model.User{}).
			Where("users.deleted_at IS NULL").
			Joins("INNER JOIN user_companies ON user_companies.user_id = users.id").
			Where("user_companies.company_id = ? AND user_companies.deleted_at IS NULL", companyID)
		if req.Search != "" {
			searchPattern := "%" + req.Search + "%"
			countQuery = countQuery.Where("users.email ILIKE ? OR users.first_name ILIKE ? OR users.last_name ILIKE ?", searchPattern, searchPattern, searchPattern)
		}
		if err := countQuery.Distinct("users.id").Count(&total).Error; err != nil {
			return nil, 0, err
		}
	} else {
		if err := query.Count(&total).Error; err != nil {
			return nil, 0, err
		}
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	err := query.
		Preload("UserCompanies.Company").
		Order("users.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	return users, total, err
}

func (r *superadminRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).
		Preload("UserCompanies.Company").
		Preload("UserCompanies.Role").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *superadminRepository) CreateUser(ctx context.Context, user *model.User) error {
	// Only insert essential fields to avoid foreign key constraint violations
	// RoleID and CompanyID are deprecated, managed by user_companies table
	return r.db.WithContext(ctx).
		Select("id", "email", "password", "first_name", "last_name", "is_superadmin", "created_at", "updated_at").
		Create(user).Error
}

func (r *superadminRepository) UpdateUser(ctx context.Context, user *model.User) error {
	// Only update essential fields to avoid foreign key constraint violations
	// RoleID and CompanyID are deprecated, managed by user_companies table
	// Password will only be updated if it's not empty (hashed password)
	updates := map[string]interface{}{
		"email":         user.Email,
		"first_name":    user.FirstName,
		"last_name":     user.LastName,
		"is_superadmin": user.IsSuperadmin,
		"updated_at":    time.Now(),
	}
	
	// Only update password if it's provided (non-empty, meaning it's been hashed)
	if user.Password != "" {
		updates["password"] = user.Password
	}
	
	return r.db.WithContext(ctx).
		Model(user).
		Omit("role_id", "company_id", "id", "created_at", "deleted_at"). // Explicitly omit deprecated fields and protected fields
		Updates(updates).Error
}

func (r *superadminRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, "id = ?", id).Error
}

// Company management
func (r *superadminRepository) ListAllCompanies(ctx context.Context, req *ListCompaniesRequest) ([]*model.Company, int64, error) {
	var companies []*model.Company
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Company{}).
		Where("deleted_at IS NULL")

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		// Search by company name OR PIC name
		query = query.Where("name ILIKE ? OR pic_name ILIKE ?", searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&companies).Error

	return companies, total, err
}

func (r *superadminRepository) GetCompanyByID(ctx context.Context, id uuid.UUID) (*model.Company, error) {
	var company model.Company
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&company).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &company, nil
}

func (r *superadminRepository) GetUsersByCompanyID(ctx context.Context, companyID uuid.UUID) ([]*model.User, error) {
	var users []*model.User
	err := r.db.WithContext(ctx).
		Joins("INNER JOIN user_companies ON user_companies.user_id = users.id").
		Where("user_companies.company_id = ? AND user_companies.deleted_at IS NULL AND users.deleted_at IS NULL", companyID).
		Preload("UserCompanies", "company_id = ? AND deleted_at IS NULL", companyID).
		Preload("UserCompanies.Role").
		Find(&users).Error
	return users, err
}

func (r *superadminRepository) CreateCompany(ctx context.Context, company *model.Company) error {
	return r.db.WithContext(ctx).Create(company).Error
}

func (r *superadminRepository) UpdateCompany(ctx context.Context, company *model.Company) error {
	return r.db.WithContext(ctx).Save(company).Error
}

func (r *superadminRepository) DeleteCompany(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.Company{}, "id = ?", id).Error
}

// User-Company assignment
func (r *superadminRepository) AssignUserToCompany(ctx context.Context, userCompany *model.UserCompany) error {
	return r.db.WithContext(ctx).Create(userCompany).Error
}

func (r *superadminRepository) GetUserCompanies(ctx context.Context, userID uuid.UUID) ([]*model.UserCompany, error) {
	var userCompanies []*model.UserCompany
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("Role").
		Where("user_id = ?", userID).
		Find(&userCompanies).Error
	return userCompanies, err
}

func (r *superadminRepository) RemoveUserFromCompany(ctx context.Context, userID, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Delete(&model.UserCompany{}, "user_id = ? AND company_id = ?", userID, companyID).Error
}

// Dashboard
func (r *superadminRepository) GetDashboard(ctx context.Context, req *DashboardRequest) (*DashboardData, error) {
	data := &DashboardData{}

	// Parse company_id if provided
	var companyID uuid.UUID
	if req.CompanyID != "" {
		var err error
		companyID, err = uuid.Parse(req.CompanyID)
		if err != nil {
			return nil, err
		}
	}

	// Total companies (filter by company_id if provided)
	companyQuery := r.db.WithContext(ctx).Model(&model.Company{})
	if req.CompanyID != "" {
		companyQuery = companyQuery.Where("id = ?", companyID)
	}
	if err := companyQuery.Count(&data.TotalCompanies).Error; err != nil {
		return nil, err
	}

	// Total users (if company_id is provided, count users in that company)
	userQuery := r.db.WithContext(ctx).Model(&model.User{})
	if req.CompanyID != "" {
		userQuery = userQuery.
			Joins("INNER JOIN user_companies ON user_companies.user_id = users.id").
			Where("user_companies.company_id = ? AND user_companies.deleted_at IS NULL", companyID)
	}
	if err := userQuery.Count(&data.TotalUsers).Error; err != nil {
		return nil, err
	}

	// Build date range filter
	var dateFrom, dateTo string
	if req.DateFrom != "" {
		dateFrom = req.DateFrom
	} else {
		// Default to today if no date_from provided
		dateFrom = time.Now().Format("2006-01-02")
	}
	if req.DateTo != "" {
		dateTo = req.DateTo
	} else {
		// Default to today if no date_to provided
		dateTo = time.Now().Format("2006-01-02")
	}

	// Daily transactions per company (with date range and company filter)
	var dailyTxns []DailyTransactionRow
	query := `
		SELECT 
			c.id as company_id,
			c.name as company_name,
			DATE(st.trx_date) as date,
			COUNT(DISTINCT st.id) as count
		FROM stock_transactions st
		JOIN companies c ON c.id = st.company_id
		WHERE DATE(st.trx_date) >= ? AND DATE(st.trx_date) <= ?
	`
	args := []interface{}{dateFrom, dateTo}
	if req.CompanyID != "" {
		query += ` AND c.id = ?`
		args = append(args, companyID)
	}
	query += `
		GROUP BY c.id, c.name, DATE(st.trx_date)
		ORDER BY c.name, date DESC
	`
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&dailyTxns).Error; err != nil {
		return nil, err
	}
	data.DailyTransactions = dailyTxns

	// Company transaction summary (aggregated by type, with date range and company filter)
	var companyTxns []CompanyTransactionRow
	query = `
		SELECT 
			c.id as company_id,
			c.name as company_name,
			COUNT(DISTINCT CASE WHEN st.trx_type = 'IN' THEN st.id END) as total_in,
			COUNT(DISTINCT CASE WHEN st.trx_type = 'OUT' THEN st.id END) as total_out,
			COUNT(DISTINCT CASE WHEN st.trx_type LIKE 'ADJUST%' THEN st.id END) as total_adjust,
			COALESCE(SUM(CASE WHEN st.trx_type IN ('IN', 'ADJUST_IN') THEN stl.qty ELSE 0 END), 0) as total_in_qty,
			COALESCE(SUM(CASE WHEN st.trx_type IN ('OUT', 'ADJUST_OUT') THEN stl.qty ELSE 0 END), 0) as total_out_qty
		FROM companies c
		LEFT JOIN stock_transactions st ON st.company_id = c.id
		LEFT JOIN stock_transaction_lines stl ON stl.transaction_id = st.id
		WHERE (st.id IS NULL OR (DATE(st.trx_date) >= ? AND DATE(st.trx_date) <= ?))
	`
	args = []interface{}{dateFrom, dateTo}
	if req.CompanyID != "" {
		query += ` AND c.id = ?`
		args = append(args, companyID)
	}
	query += `
		GROUP BY c.id, c.name
		ORDER BY c.name
	`
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&companyTxns).Error; err != nil {
		return nil, err
	}
	data.CompanyTransactions = companyTxns

	return data, nil
}

// Data overview (superadmin read-only)
func (r *superadminRepository) ListFacilities(ctx context.Context, filter *ListFacilitiesFilter) ([]*model.Facility, int64, error) {
	var facilities []*model.Facility
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Facility{}).
		Where("deleted_at IS NULL")

	if filter.CompanyID != nil {
		query = query.Where("company_id = ?", *filter.CompanyID)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ?", like, like)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	limit := filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&facilities).Error
	return facilities, total, err
}

func (r *superadminRepository) GetFacilityByID(ctx context.Context, id uuid.UUID) (*model.Facility, error) {
	var facility model.Facility
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&facility).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &facility, nil
}

func (r *superadminRepository) ListFacilitySKUs(ctx context.Context, filter *ListFacilitySKUFilter) ([]*model.FacilitySKU, int64, error) {
	var items []*model.FacilitySKU
	var total int64

	query := r.db.WithContext(ctx).Model(&model.FacilitySKU{}).
		Where("facility_skus.deleted_at IS NULL")

	if filter.CompanyID != nil {
		query = query.Where("facility_skus.company_id = ?", *filter.CompanyID)
	}
	if filter.FacilityID != nil {
		query = query.Where("facility_skus.facility_id = ?", *filter.FacilityID)
	}
	if filter.SkuID != nil {
		query = query.Where("facility_skus.sku_id = ?", *filter.SkuID)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		// Search in facility_sku description, SKU name, and SKU code
		query = query.Joins("JOIN skus ON skus.id = facility_skus.sku_id AND skus.deleted_at IS NULL").
			Where("facility_skus.description ILIKE ? OR skus.name ILIKE ? OR skus.sku_code ILIKE ?", like, like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	limit := filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, total, err
}

func (r *superadminRepository) ListTransactions(ctx context.Context, filter *ListTransactionsFilter) ([]*model.StockTransaction, int64, error) {
	var items []*model.StockTransaction
	var total int64

	query := r.db.WithContext(ctx).Model(&model.StockTransaction{}).
		Where("deleted_at IS NULL")

	if filter.CompanyID != nil {
		query = query.Where("company_id = ?", *filter.CompanyID)
	}
	if filter.FacilityID != nil {
		query = query.Joins("JOIN stock_transaction_lines stl ON stl.transaction_id = stock_transactions.id").
			Where("stl.facility_id = ?", *filter.FacilityID)
	}
	if filter.TrxType != "" {
		query = query.Where("trx_type = ?", filter.TrxType)
	}
	if filter.DateFrom != nil {
		query = query.Where("trx_date >= ?", filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("trx_date <= ?", filter.DateTo)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	limit := filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	err := query.Preload("Lines.SKU").
		Preload("Lines.Facility").
		Preload("CreatedByUser").
		Order("trx_date DESC, created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, total, err
}

// stockOnHandQueryResult struct for query result with all needed fields
type stockOnHandQueryResult struct {
	BalanceID     uuid.UUID  `gorm:"column:balance_id"`
	CompanyID     uuid.UUID  `gorm:"column:company_id"`
	FacilityID    uuid.UUID  `gorm:"column:facility_id"`
	SKUID         uuid.UUID  `gorm:"column:sku_id"`
	OnHandQty     float64    `gorm:"column:on_hand_qty"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
	FacilitySKUID uuid.UUID  `gorm:"column:facility_sku_id"`
	SKUCode       string     `gorm:"column:sku_code"`
	SKUName       string     `gorm:"column:sku_name"`
	Category      string     `gorm:"column:category"`
	Unit          string     `gorm:"column:unit"`
	MinStock      float64    `gorm:"column:min_stock"`
	MaxStock      float64    `gorm:"column:max_stock"`
	Status        string     `gorm:"column:status"`
	LastMovement  *time.Time `gorm:"column:last_movement"`
}

func (r *superadminRepository) ListStockOnHand(ctx context.Context, filter *ListStockOnHandFilter) ([]*StockOnHandData, int64, error) {
	var queryResults []stockOnHandQueryResult
	var total int64

	// Driver table: facility_skus. LEFT JOIN stock_balances so every registered facility+sku appears.
	// Facility SKUs with no stock_balance (e.g. newly created, no transaction yet) appear with on_hand_qty 0 and status 'out_of_stock'.
	baseQuery := `
		SELECT 
			COALESCE(sb.id, '00000000-0000-0000-0000-000000000000'::uuid) as balance_id,
			facility_skus.company_id,
			facility_skus.facility_id,
			facility_skus.sku_id,
			COALESCE(sb.on_hand_qty, 0) as on_hand_qty,
			COALESCE(sb.updated_at, facility_skus.updated_at) as updated_at,
			facility_skus.id as facility_sku_id,
			skus.sku_code,
			skus.name as sku_name,
			COALESCE(skus.category, '') as category,
			skus.unit,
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
			) as last_movement
		FROM facility_skus
		JOIN facilities ON facilities.id = facility_skus.facility_id AND facilities.deleted_at IS NULL
		JOIN skus ON skus.id = facility_skus.sku_id AND skus.deleted_at IS NULL
		LEFT JOIN stock_balances sb ON sb.facility_id = facility_skus.facility_id AND sb.sku_id = facility_skus.sku_id AND sb.company_id = facility_skus.company_id
		WHERE facility_skus.deleted_at IS NULL
	`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.CompanyID != nil {
		baseQuery += fmt.Sprintf(" AND facility_skus.company_id = $%d", argIndex)
		args = append(args, *filter.CompanyID)
		argIndex++
	}
	if filter.FacilityID != nil {
		baseQuery += fmt.Sprintf(" AND facility_skus.facility_id = $%d", argIndex)
		args = append(args, *filter.FacilityID)
		argIndex++
	}
	if filter.SkuID != nil {
		baseQuery += fmt.Sprintf(" AND facility_skus.sku_id = $%d", argIndex)
		args = append(args, *filter.SkuID)
		argIndex++
	}

	// Build WHERE clause for status filter (one or more, comma-separated)
	statusWhere := ""
	if filter.Status != "" {
		parts := strings.Split(filter.Status, ",")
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

	page := filter.Page
	limit := filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	// Main query with pagination
	mainSQL := fmt.Sprintf("SELECT * FROM (%s) as stock_data%s ORDER BY stock_data.updated_at DESC LIMIT $%d OFFSET $%d", 
		baseQuery, statusWhere, argIndex, argIndex+1)
	args = append(args, limit, offset)
	
	err := r.db.WithContext(ctx).Raw(mainSQL, args...).Scan(&queryResults).Error
	if err != nil {
		return nil, 0, err
	}

	// Convert query results to StockOnHandData
	items := make([]*StockOnHandData, 0, len(queryResults))
	for _, qr := range queryResults {
		data := &StockOnHandData{
			BalanceID:     qr.BalanceID,
			CompanyID:     qr.CompanyID,
			FacilityID:    qr.FacilityID,
			SKUID:         qr.SKUID,
			OnHandQty:     qr.OnHandQty,
			UpdatedAt:     qr.UpdatedAt,
			FacilitySKUID: qr.FacilitySKUID,
			SKUCode:       qr.SKUCode,
			SKUName:       qr.SKUName,
			Category:      qr.Category,
			Unit:          qr.Unit,
			MinStock:      qr.MinStock,
			MaxStock:      qr.MaxStock,
			Status:        qr.Status,
			LastMovement:  qr.LastMovement,
		}
		items = append(items, data)
	}

	return items, total, nil
}


