package importdata

import (
	"StockManagementServer/internal/model"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type importService struct {
	db *gorm.DB
}

func NewImportService(db *gorm.DB) ImportService {
	return &importService{db: db}
}

// ImportSKUAndFacilitySKU imports SKU and FacilitySKU from a single CSV file
// CSV format: sku_code, sku_name, sku_unit, sku_description, facility_code, low_stock_threshold, high_stock_threshold, facility_sku_description
func (s *importService) ImportSKUAndFacilitySKU(ctx context.Context, companyID, userID uuid.UUID, file *multipart.FileHeader) (*ImportResult, error) {
	// Open the file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Read CSV
	reader := csv.NewReader(src)
	reader.TrimLeadingSpace = true

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// Validate header
	expectedHeader := []string{"sku_code", "sku_name", "sku_unit", "sku_description", "facility_code", "low_stock_threshold", "high_stock_threshold", "facility_sku_description"}
	if len(header) < len(expectedHeader) {
		return nil, fmt.Errorf("invalid CSV header, expected: %s", strings.Join(expectedHeader, ","))
	}

	result := &ImportResult{
		Errors: make([]string, 0),
	}

	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	lineNum := 1
	for {
		lineNum++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to read: %v", lineNum, err))
			continue
		}

		result.TotalRows++

		if len(record) < len(expectedHeader) {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: insufficient columns", lineNum))
			continue
		}

		skuCode := strings.TrimSpace(record[0])
		skuName := strings.TrimSpace(record[1])
		skuUnit := strings.TrimSpace(record[2])
		skuDescription := strings.TrimSpace(record[3])
		facilityCode := strings.TrimSpace(record[4])
		lowThresholdStr := strings.TrimSpace(record[5])
		highThresholdStr := strings.TrimSpace(record[6])
		facilitySKUDescription := strings.TrimSpace(record[7])

		// Validate required fields
		if skuCode == "" || skuName == "" || skuUnit == "" || facilityCode == "" {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: missing required fields", lineNum))
			continue
		}

		// Parse thresholds
		lowThreshold, _ := strconv.ParseFloat(lowThresholdStr, 64)
		highThreshold, _ := strconv.ParseFloat(highThresholdStr, 64)

		// Find or create SKU (only if not deleted)
		var sku model.SKU
		err = tx.Where("sku_code = ? AND deleted_at IS NULL", skuCode).First(&sku).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Create new SKU
				sku = model.SKU{
					SKUCode:     skuCode,
					Name:        skuName,
					Unit:        skuUnit,
					Description: skuDescription,
					Category:    "", // Category not in CSV import format, can be updated later
					Status:      "active",
				}
				if err := tx.Create(&sku).Error; err != nil {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to create SKU: %v", lineNum, err))
					continue
				}
			} else {
				result.FailedRows++
				result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to query SKU: %v", lineNum, err))
				continue
			}
		}

		// Find facility
		var facility model.Facility
		err = tx.Where("company_id = ? AND code = ?", companyID, facilityCode).First(&facility).Error
		if err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: facility with code '%s' not found", lineNum, facilityCode))
			continue
		}

		// Check if FacilitySKU already exists
		var existingFacilitySKU model.FacilitySKU
		err = tx.Where("company_id = ? AND facility_id = ? AND sku_id = ?", companyID, facility.ID, sku.ID).First(&existingFacilitySKU).Error
		if err == nil {
			// Update existing
			existingFacilitySKU.Description = facilitySKUDescription
			existingFacilitySKU.LowStockThreshold = lowThreshold
			existingFacilitySKU.HighStockThreshold = highThreshold
			if err := tx.Save(&existingFacilitySKU).Error; err != nil {
				result.FailedRows++
				result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to update FacilitySKU: %v", lineNum, err))
				continue
			}
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new FacilitySKU
			facilitySKU := model.FacilitySKU{
				CompanyID:          companyID,
				FacilityID:         facility.ID,
				SkuId:              sku.ID,
				Description:        facilitySKUDescription,
				LowStockThreshold:  lowThreshold,
				HighStockThreshold: highThreshold,
				Status:             "active",
			}
			if err := tx.Create(&facilitySKU).Error; err != nil {
				result.FailedRows++
				result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to create FacilitySKU: %v", lineNum, err))
				continue
			}
		} else {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to query FacilitySKU: %v", lineNum, err))
			continue
		}

		result.SuccessRows++
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	result.SuccessDetail = fmt.Sprintf("Successfully imported %d rows out of %d total rows", result.SuccessRows, result.TotalRows)

	return result, nil
}

// ImportStockAdjustment imports stock adjustments from CSV
// CSV format: facility_code, sku_code, qty, uom, note, reference_no
func (s *importService) ImportStockAdjustment(ctx context.Context, companyID, userID uuid.UUID, file *multipart.FileHeader) (*ImportResult, error) {
	// Open the file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Read CSV
	reader := csv.NewReader(src)
	reader.TrimLeadingSpace = true

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// Validate header
	expectedHeader := []string{"facility_code", "sku_code", "qty", "uom", "note", "reference_no"}
	if len(header) < len(expectedHeader) {
		return nil, fmt.Errorf("invalid CSV header, expected: %s", strings.Join(expectedHeader, ","))
	}

	result := &ImportResult{
		Errors: make([]string, 0),
	}

	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Generate transaction number
	trxNo := fmt.Sprintf("ADJ-%d", time.Now().Unix())

	// Create stock transaction
	stockTransaction := model.StockTransaction{
		CompanyID:     companyID,
		TrxNo:         trxNo,
		TrxType:       model.TrxTypeAdjustIn,
		TrxDate:       time.Now(),
		ReferenceNo:   "CSV Import",
		ReferenceType: "CSV",
		Note:          "Imported from CSV file",
		CreatedBy:     userID,
	}
	if err := tx.Create(&stockTransaction).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create stock transaction: %w", err)
	}

	lineNum := 1
	for {
		lineNum++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to read: %v", lineNum, err))
			continue
		}

		result.TotalRows++

		if len(record) < len(expectedHeader) {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: insufficient columns", lineNum))
			continue
		}

		facilityCode := strings.TrimSpace(record[0])
		skuCode := strings.TrimSpace(record[1])
		qtyStr := strings.TrimSpace(record[2])
		uom := strings.TrimSpace(record[3])
		note := strings.TrimSpace(record[4])
		_ = strings.TrimSpace(record[5]) // referenceNo - reserved for future use

		// Validate required fields
		if facilityCode == "" || skuCode == "" || qtyStr == "" || uom == "" {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: missing required fields", lineNum))
			continue
		}

		// Parse qty
		qty, err := strconv.ParseFloat(qtyStr, 64)
		if err != nil || qty <= 0 {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: invalid quantity", lineNum))
			continue
		}

		// Find facility
		var facility model.Facility
		err = tx.Where("company_id = ? AND code = ?", companyID, facilityCode).First(&facility).Error
		if err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: facility with code '%s' not found", lineNum, facilityCode))
			continue
		}

		// Find SKU (only if not deleted)
		var sku model.SKU
		err = tx.Where("sku_code = ? AND deleted_at IS NULL", skuCode).First(&sku).Error
		if err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: SKU with code '%s' not found", lineNum, skuCode))
			continue
		}

		// Create transaction line
		transactionLine := model.StockTransactionLine{
			TransactionID: stockTransaction.ID,
			FacilityID:    facility.ID,
			SkuId:         sku.ID,
			Qty:           qty,
			UOM:           uom,
			Note:          note,
		}
		if err := tx.Create(&transactionLine).Error; err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to create transaction line: %v", lineNum, err))
			continue
		}

		// Update stock balance
		var stockBalance model.StockBalance
		err = tx.Where("company_id = ? AND facility_id = ? AND sku_id = ?", companyID, facility.ID, sku.ID).First(&stockBalance).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Create new stock balance
				stockBalance = model.StockBalance{
					CompanyID:  companyID,
					FacilityID: facility.ID,
					SkuId:      sku.ID,
					OnHandQty:  qty,
				}
				if err := tx.Create(&stockBalance).Error; err != nil {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to create stock balance: %v", lineNum, err))
					continue
				}
			} else {
				result.FailedRows++
				result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to query stock balance: %v", lineNum, err))
				continue
			}
		} else {
			// Update existing stock balance
			stockBalance.OnHandQty += qty
			if err := tx.Save(&stockBalance).Error; err != nil {
				result.FailedRows++
				result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to update stock balance: %v", lineNum, err))
				continue
			}
		}

		result.SuccessRows++
	}

	if result.SuccessRows == 0 {
		tx.Rollback()
		return result, errors.New("no rows were successfully imported")
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	result.SuccessDetail = fmt.Sprintf("Successfully imported %d rows out of %d total rows. Transaction No: %s", result.SuccessRows, result.TotalRows, trxNo)

	return result, nil
}

