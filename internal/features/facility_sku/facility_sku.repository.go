package facility_sku

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type facilitySKURepository struct {
	db *gorm.DB
}

func NewFacilitySKURepository(db *gorm.DB) FacilitySKURepository {
	return &facilitySKURepository{db: db}
}

func (r *facilitySKURepository) Create(ctx context.Context, fs *model.FacilitySKU) error {
	// Generate ID if not set
	if fs.ID == uuid.Nil {
		fs.ID = uuid.New()
	}

	// Set timestamps if not set
	now := time.Now()
	if fs.CreatedAt.IsZero() {
		fs.CreatedAt = now
	}
	if fs.UpdatedAt.IsZero() {
		fs.UpdatedAt = now
	}

	// Debug: Log what we're trying to insert
	fmt.Printf("DEBUG Create: Attempting to insert FacilitySKU - ID=%s, CompanyID=%s, FacilityID=%s, SkuID=%s, Status=%s\n",
		fs.ID, fs.CompanyID, fs.FacilityID, fs.SkuId, fs.Status)

	// Validate UUIDs are not nil
	if fs.CompanyID == uuid.Nil {
		return errors.New("company_id cannot be nil")
	}
	if fs.FacilityID == uuid.Nil {
		return errors.New("facility_id cannot be nil")
	}
	if fs.SkuId == uuid.Nil {
		return errors.New("sku_id cannot be nil")
	}

	// Use raw SQL to ensure correct column names
	query := `
		INSERT INTO facility_skus (id, company_id, facility_id, sku_id, description, low_stock_threshold, high_stock_threshold, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	result := r.db.WithContext(ctx).Exec(query,
		fs.ID,
		fs.CompanyID,
		fs.FacilityID,
		fs.SkuId,
		fs.Description,
		fs.LowStockThreshold,
		fs.HighStockThreshold,
		fs.Status,
		fs.CreatedAt,
		fs.UpdatedAt,
	)

	if result.Error != nil {
		fmt.Printf("DEBUG Create: INSERT failed - Error=%v\n", result.Error)
		return result.Error
	}

	rowsAffected := result.RowsAffected
	fmt.Printf("DEBUG Create: INSERT executed - RowsAffected=%d\n", rowsAffected)

	if rowsAffected == 0 {
		fmt.Printf("DEBUG Create: WARNING - No rows affected by INSERT!\n")
		return errors.New("insert failed: no rows affected")
	}
	// Verify the insert by querying it back
	type FacilitySKURow struct {
		ID                 string
		CompanyID          string
		FacilityID         string
		SkuID              string
		Description        string
		LowStockThreshold  float64
		HighStockThreshold float64
		Status             string
		CreatedAt          time.Time
		UpdatedAt          time.Time
		DeletedAt          *time.Time
	}
	var verifyRow FacilitySKURow
	verifyQuery := `
		SELECT id, company_id, facility_id, sku_id, description, low_stock_threshold, high_stock_threshold, status, created_at, updated_at, deleted_at
		FROM facility_skus
		WHERE id = $1 AND deleted_at IS NULL
		LIMIT 1
	`
	err := r.db.WithContext(ctx).Raw(verifyQuery, fs.ID).Scan(&verifyRow).Error
	if err == nil && verifyRow.ID != "" {
		fmt.Printf("DEBUG Create: Verified insert - ID=%s, CompanyID=%s, FacilityID=%s, SkuID=%s\n", verifyRow.ID, verifyRow.CompanyID, verifyRow.FacilityID, verifyRow.SkuID)
	} else {
		fmt.Printf("DEBUG Create: Verification failed - ID=%s, Error=%v\n", fs.ID, err)
	}
	return nil
}

func (r *facilitySKURepository) FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.FacilitySKU, error) {
	// Use raw SQL with explicit column mapping
	// Scan to string first, then parse to UUID to avoid scan errors
	type FacilitySKURow struct {
		ID                 string
		CompanyID          string
		FacilityID         string
		SkuID              string `gorm:"column:sku_id"`
		Description        string
		LowStockThreshold  float64
		HighStockThreshold float64
		Status             string
		CreatedAt          time.Time
		UpdatedAt          time.Time
		DeletedAt          *time.Time
	}

	var row FacilitySKURow
	query := `
		SELECT id, company_id, facility_id, sku_id, description, low_stock_threshold, high_stock_threshold, status, created_at, updated_at, deleted_at
		FROM facility_skus
		WHERE id = $1 AND company_id = $2 AND deleted_at IS NULL
		LIMIT 1
	`
	err := r.db.WithContext(ctx).Raw(query, id, companyID).Scan(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	// Check if row was actually found (Scan doesn't return error when no rows found)
	if row.ID == "" {
		return nil, nil
	}

	// Parse UUIDs from strings
	idParsed, _ := uuid.Parse(row.ID)
	companyIDParsed, _ := uuid.Parse(row.CompanyID)
	facilityIDParsed, _ := uuid.Parse(row.FacilityID)
	skuIDParsed, _ := uuid.Parse(row.SkuID)

	fs := &model.FacilitySKU{
		ID:                 idParsed,
		CompanyID:          companyIDParsed,
		FacilityID:         facilityIDParsed,
		SkuId:              skuIDParsed,
		Description:        row.Description,
		LowStockThreshold:  row.LowStockThreshold,
		HighStockThreshold: row.HighStockThreshold,
		Status:             row.Status,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}

	// Manually load SKU if needed (only if not deleted)
	if fs.SkuId != uuid.Nil {
		var sku model.SKU
		if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", fs.SkuId).First(&sku).Error; err == nil {
			fs.SKU = &sku
		}
	}
	return fs, nil
}

func (r *facilitySKURepository) FindByFacilityAndSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) (*model.FacilitySKU, error) {
	// Use raw SQL with explicit column mapping
	// Scan to string first, then parse to UUID to avoid scan errors
	type FacilitySKURow struct {
		ID                 string
		CompanyID          string
		FacilityID         string
		SkuID              string `gorm:"column:sku_id"`
		Description        string
		LowStockThreshold  float64
		HighStockThreshold float64
		Status             string
		CreatedAt          time.Time
		UpdatedAt          time.Time
		DeletedAt          *time.Time
	}

	var row FacilitySKURow

	// Debug: Check total rows in facility_skus table
	var totalCount int64
	r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM facility_skus WHERE deleted_at IS NULL").Scan(&totalCount)
	fmt.Printf("DEBUG FindByFacilityAndSKU: Total rows in facility_skus table: %d\n", totalCount)

	// Debug: Check rows for this facility and sku (ignoring company)
	var matchCount int64
	r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM facility_skus WHERE facility_id = $1 AND sku_id = $2 AND deleted_at IS NULL", facilityID, skuID).Scan(&matchCount)
	fmt.Printf("DEBUG FindByFacilityAndSKU: Rows matching FacilityID=%s and SkuID=%s: %d\n", facilityID, skuID, matchCount)

	query := `
		SELECT id, company_id, facility_id, sku_id, description, low_stock_threshold, high_stock_threshold, status, created_at, updated_at, deleted_at
		FROM facility_skus
		WHERE facility_id = $1 AND sku_id = $2 AND company_id = $3 AND deleted_at IS NULL
		LIMIT 1
	`
	fmt.Printf("DEBUG FindByFacilityAndSKU: Executing query with FacilityID=%s, SkuID=%s, CompanyID=%s\n", facilityID, skuID, companyID)
	err := r.db.WithContext(ctx).Raw(query, facilityID, skuID, companyID).Scan(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Printf("DEBUG FindByFacilityAndSKU: Record not found (gorm error) - FacilityID=%s, SkuID=%s, CompanyID=%s\n", facilityID, skuID, companyID)
			return nil, nil
		}
		fmt.Printf("DEBUG FindByFacilityAndSKU: Query error - FacilityID=%s, SkuID=%s, CompanyID=%s, Error=%v\n", facilityID, skuID, companyID, err)
		return nil, err
	}

	// Check if row was actually found (Scan doesn't return error when no rows found)
	if row.ID == "" {
		fmt.Printf("DEBUG FindByFacilityAndSKU: Record not found (empty ID) - FacilityID=%s, SkuID=%s, CompanyID=%s\n", facilityID, skuID, companyID)
		return nil, nil
	}

	fmt.Printf("DEBUG FindByFacilityAndSKU: Record found - ID=%s, FacilityID=%s, SkuID=%s, CompanyID=%s\n", row.ID, row.FacilityID, row.SkuID, row.CompanyID)

	// Parse UUIDs from strings
	id, _ := uuid.Parse(row.ID)
	companyIDParsed, _ := uuid.Parse(row.CompanyID)
	facilityIDParsed, _ := uuid.Parse(row.FacilityID)
	skuIDParsed, _ := uuid.Parse(row.SkuID)

	fs := &model.FacilitySKU{
		ID:                 id,
		CompanyID:          companyIDParsed,
		FacilityID:         facilityIDParsed,
		SkuId:              skuIDParsed,
		Description:        row.Description,
		LowStockThreshold:  row.LowStockThreshold,
		HighStockThreshold: row.HighStockThreshold,
		Status:             row.Status,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}

	// Manually load SKU if needed (only if not deleted)
	if fs.SkuId != uuid.Nil {
		var sku model.SKU
		if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", fs.SkuId).First(&sku).Error; err == nil {
			fs.SKU = &sku
		}
	}
	return fs, nil
}

func (r *facilitySKURepository) ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID, req *ListFacilitySKURequest) ([]model.FacilitySKU, int64, error) {
	// Use raw SQL with explicit column mapping
	// Scan to string first, then parse to UUID to avoid scan errors
	type FacilitySKURow struct {
		ID                 string
		CompanyID          string
		FacilityID         string
		SkuID              string `gorm:"column:sku_id"`
		Description        string
		LowStockThreshold  float64
		HighStockThreshold float64
		Status             string
		CreatedAt          time.Time
		UpdatedAt          time.Time
		DeletedAt          *time.Time
	}

	// Get facility's company_id to ensure we query with correct company_id
	facilityCompanyID, err := r.GetFacilityCompanyID(ctx, facilityID)
	if err != nil {
		// Facility not found, return empty
		fmt.Printf("DEBUG ListByFacility: Facility not found for facilityID=%s\n", facilityID)
		return []model.FacilitySKU{}, 0, nil
	}

	fmt.Printf("DEBUG ListByFacility: facilityID=%s, sessionCompanyID=%s, facilityCompanyID=%s\n", facilityID, companyID, facilityCompanyID)

	// Use facility's company_id for query (not session company_id)
	// This ensures we get data even if user switches company
	// But we still verify user has access to this facility's company
	if facilityCompanyID != companyID {
		// User's session company doesn't match facility's company
		// Return empty for security
		fmt.Printf("DEBUG ListByFacility: Company mismatch - sessionCompanyID=%s != facilityCompanyID=%s\n", companyID, facilityCompanyID)
		return []model.FacilitySKU{}, 0, nil
	}

	// Build base query for counting
	countQuery := `
		SELECT COUNT(*)
		FROM facility_skus fs
		LEFT JOIN skus s ON s.id = fs.sku_id AND s.deleted_at IS NULL
		WHERE fs.facility_id = $1 AND fs.company_id = $2 AND fs.deleted_at IS NULL
	`
	countArgs := []interface{}{facilityID, facilityCompanyID}
	
	// Add search filter to count query if provided
	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		countQuery += ` AND (
			fs.description ILIKE $3 OR 
			s.name ILIKE $3 OR 
			s.sku_code ILIKE $3
		)`
		countArgs = append(countArgs, searchPattern)
	}

	// Get total count
	var total int64
	err = r.db.WithContext(ctx).Raw(countQuery, countArgs...).Scan(&total).Error
	if err != nil {
		fmt.Printf("DEBUG ListByFacility: Count query error: %v\n", err)
		return nil, 0, err
	}

	// Build query with optional search filter and pagination
	query := `
		SELECT fs.id, fs.company_id, fs.facility_id, fs.sku_id, fs.description, fs.low_stock_threshold, fs.high_stock_threshold, fs.status, fs.created_at, fs.updated_at, fs.deleted_at
		FROM facility_skus fs
		LEFT JOIN skus s ON s.id = fs.sku_id AND s.deleted_at IS NULL
		WHERE fs.facility_id = $1 AND fs.company_id = $2 AND fs.deleted_at IS NULL
	`
	args := []interface{}{facilityID, facilityCompanyID}
	argIndex := 3
	
	// Add search filter if provided
	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query += fmt.Sprintf(` AND (
			fs.description ILIKE $%d OR 
			s.name ILIKE $%d OR 
			s.sku_code ILIKE $%d
		)`, argIndex, argIndex, argIndex)
		args = append(args, searchPattern)
		argIndex++
	}
	
	query += ` ORDER BY fs.created_at DESC`
	
	// Add pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}
	offset := (req.Page - 1) * req.Limit
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, argIndex, argIndex+1)
	args = append(args, req.Limit, offset)
	
	var rows []FacilitySKURow
	err = r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error
	if err != nil {
		fmt.Printf("DEBUG ListByFacility: Query error: %v\n", err)
		return nil, 0, err
	}
	fmt.Printf("DEBUG ListByFacility: Found %d rows with company_id filter (page=%d, limit=%d, total=%d)\n", len(rows), req.Page, req.Limit, total)

	list := make([]model.FacilitySKU, 0, len(rows))
	for _, row := range rows {
		// Parse UUIDs from strings
		id, _ := uuid.Parse(row.ID)
		companyIDParsed, _ := uuid.Parse(row.CompanyID)
		facilityIDParsed, _ := uuid.Parse(row.FacilityID)
		skuIDParsed, _ := uuid.Parse(row.SkuID)

		fs := model.FacilitySKU{
			ID:                 id,
			CompanyID:          companyIDParsed,
			FacilityID:        facilityIDParsed,
			SkuId:             skuIDParsed,
			Description:       row.Description,
			LowStockThreshold: row.LowStockThreshold,
			HighStockThreshold: row.HighStockThreshold,
			Status:            row.Status,
			CreatedAt:         row.CreatedAt,
			UpdatedAt:         row.UpdatedAt,
		}
		// Manually load SKU if needed (only if not deleted)
		if fs.SkuId != uuid.Nil {
			var sku model.SKU
			if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", fs.SkuId).First(&sku).Error; err == nil {
				fs.SKU = &sku
			}
		}
		list = append(list, fs)
	}
	return list, total, nil
}

func (r *facilitySKURepository) Update(ctx context.Context, fs *model.FacilitySKU) error {
	// Use raw SQL to avoid GORM naming issues
	query := `
		UPDATE facility_skus 
		SET description = $1, low_stock_threshold = $2, high_stock_threshold = $3, status = $4, updated_at = $5
		WHERE id = $6
	`
	return r.db.WithContext(ctx).Exec(query,
		fs.Description,
		fs.LowStockThreshold,
		fs.HighStockThreshold,
		fs.Status,
		fs.UpdatedAt,
		fs.ID,
	).Error
}

func (r *facilitySKURepository) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	// Use raw SQL to avoid GORM naming issues
	query := `UPDATE facility_skus SET deleted_at = NOW() WHERE id = $1 AND company_id = $2 AND deleted_at IS NULL`
	return r.db.WithContext(ctx).Exec(query, id, companyID).Error
}

func (r *facilitySKURepository) GetFacilityCompanyID(ctx context.Context, facilityID uuid.UUID) (uuid.UUID, error) {
	var companyIDStr string
	query := `SELECT company_id FROM facilities WHERE id = $1 AND deleted_at IS NULL`
	err := r.db.WithContext(ctx).Raw(query, facilityID).Scan(&companyIDStr).Error
	if err != nil {
		fmt.Printf("DEBUG GetFacilityCompanyID: Error querying facility %s: %v\n", facilityID, err)
		return uuid.Nil, err
	}
	if companyIDStr == "" {
		fmt.Printf("DEBUG GetFacilityCompanyID: Empty company_id for facility %s\n", facilityID)
		return uuid.Nil, errors.New("facility not found")
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		fmt.Printf("DEBUG GetFacilityCompanyID: Error parsing company_id '%s' for facility %s: %v\n", companyIDStr, facilityID, err)
		return uuid.Nil, err
	}
	fmt.Printf("DEBUG GetFacilityCompanyID: Facility %s has company_id %s\n", facilityID, companyID)
	return companyID, nil
}
