package superadmin

import (
	"StockManagementServer/internal/model"
	"context"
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

	query := r.db.WithContext(ctx).Model(&model.User{})

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?", searchPattern, searchPattern, searchPattern)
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
		Find(&users).Error

	return users, total, err
}

func (r *superadminRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).
		Preload("UserCompanies.Company").
		Preload("UserCompanies.Role").
		Where("id = ?", id).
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
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *superadminRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, "id = ?", id).Error
}

// Company management
func (r *superadminRepository) ListAllCompanies(ctx context.Context, req *ListCompaniesRequest) ([]*model.Company, int64, error) {
	var companies []*model.Company
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Company{})

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("name ILIKE ?", searchPattern)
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
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&company).Error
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
		Where("user_companies.company_id = ? AND user_companies.deleted_at IS NULL", companyID).
		Preload("UserCompanies", "company_id = ?", companyID).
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

	query := r.db.WithContext(ctx).Model(&model.Facility{})

	if filter.CompanyID != nil {
		query = query.Where("company_id = ?", *filter.CompanyID)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ?", like, like)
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

func (r *superadminRepository) ListFacilitySKUs(ctx context.Context, filter *ListFacilitySKUFilter) ([]*model.FacilitySKU, int64, error) {
	var items []*model.FacilitySKU
	var total int64

	query := r.db.WithContext(ctx).Model(&model.FacilitySKU{})

	if filter.CompanyID != nil {
		query = query.Where("company_id = ?", *filter.CompanyID)
	}
	if filter.FacilityID != nil {
		query = query.Where("facility_id = ?", *filter.FacilityID)
	}
	if filter.SkuID != nil {
		query = query.Where("sku_id = ?", *filter.SkuID)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("description ILIKE ?", like)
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

	query := r.db.WithContext(ctx).Model(&model.StockTransaction{})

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

	err := query.Preload("Lines").
		Order("trx_date DESC, created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, total, err
}

func (r *superadminRepository) ListStockOnHand(ctx context.Context, filter *ListStockOnHandFilter) ([]*model.StockBalance, int64, error) {
	var items []*model.StockBalance
	var total int64

	query := r.db.WithContext(ctx).Model(&model.StockBalance{})

	if filter.CompanyID != nil {
		query = query.Where("company_id = ?", *filter.CompanyID)
	}
	if filter.FacilityID != nil {
		query = query.Where("facility_id = ?", *filter.FacilityID)
	}
	if filter.SkuID != nil {
		query = query.Where("sku_id = ?", *filter.SkuID)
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

	err := query.Order("updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, total, err
}


