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

		// Find or create SKU (check including deleted ones due to unique constraint)
		var sku model.SKU
		err = tx.Unscoped().Where("sku_code = ?", skuCode).First(&sku).Error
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
		} else {
			// SKU exists (may be deleted or not)
			if sku.DeletedAt.Valid {
				// SKU was deleted, restore it and update
				sku.Name = skuName
				sku.Unit = skuUnit
				sku.Description = skuDescription
				sku.Category = "" // Category not in CSV import format
				sku.Status = "active"
				sku.DeletedAt = gorm.DeletedAt{} // Clear deleted_at to restore
				if err := tx.Unscoped().Save(&sku).Error; err != nil {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to restore SKU: %v", lineNum, err))
					continue
				}
			} else {
				// SKU exists and not deleted, update it
				sku.Name = skuName
				sku.Unit = skuUnit
				sku.Description = skuDescription
				// Don't update Category if not in CSV
				// Status remains as is
				if err := tx.Save(&sku).Error; err != nil {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to update SKU: %v", lineNum, err))
					continue
				}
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

		// Check if FacilitySKU already exists (including deleted ones)
		var existingFacilitySKU model.FacilitySKU
		err = tx.Unscoped().Where("company_id = ? AND facility_id = ? AND sku_id = ?", companyID, facility.ID, sku.ID).First(&existingFacilitySKU).Error
		if err == nil {
			// FacilitySKU exists (may be deleted or not)
			if existingFacilitySKU.DeletedAt.Valid {
				// FacilitySKU was deleted, restore it and update
				existingFacilitySKU.Description = facilitySKUDescription
				existingFacilitySKU.LowStockThreshold = lowThreshold
				existingFacilitySKU.HighStockThreshold = highThreshold
				existingFacilitySKU.Status = "active"
				existingFacilitySKU.DeletedAt = gorm.DeletedAt{} // Clear deleted_at to restore
				if err := tx.Unscoped().Save(&existingFacilitySKU).Error; err != nil {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to restore FacilitySKU: %v", lineNum, err))
					continue
				}
			} else {
				// Update existing (not deleted)
				existingFacilitySKU.Description = facilitySKUDescription
				existingFacilitySKU.LowStockThreshold = lowThreshold
				existingFacilitySKU.HighStockThreshold = highThreshold
				if err := tx.Save(&existingFacilitySKU).Error; err != nil {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to update FacilitySKU: %v", lineNum, err))
					continue
				}
			}
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new FacilitySKU
			facilitySKU := model.FacilitySKU{
				ID:                 uuid.New(), // Generate ID explicitly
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
// qty dianggap sebagai stok fisik akhir (physical count), mengikuti logic ADJUST di endpoint transaksi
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

	// Kumpulkan line ADJUST_IN dan ADJUST_OUT (mirip handleAdjustTransaction)
	// Use map to track initial balances per facility_id + sku_id to avoid double-counting
	initialBalances := make(map[string]float64) // key: "facilityID:skuID"
	balanceObjects := make(map[string]*model.StockBalance) // key: "facilityID:skuID"
	
	var linesIn []model.StockTransactionLine
	var linesOut []model.StockTransactionLine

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

		// Get or cache initial balance (only fetch once per facility_id + sku_id combination)
		balanceKey := fmt.Sprintf("%s:%s", facility.ID.String(), sku.ID.String())
		var systemQty float64
		var stockBalance *model.StockBalance
		
		if initialQty, exists := initialBalances[balanceKey]; exists {
			// Already fetched for this combination, use cached value
			systemQty = initialQty
			stockBalance = balanceObjects[balanceKey]
		} else {
			// First time seeing this combination, fetch and cache
			var balance model.StockBalance
			err = tx.Where("company_id = ? AND facility_id = ? AND sku_id = ?", companyID, facility.ID, sku.ID).First(&balance).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// Create new stock balance, systemQty awal 0
					balance = model.StockBalance{
						CompanyID:  companyID,
						FacilityID: facility.ID,
						SkuId:      sku.ID,
						OnHandQty:  0,
					}
					if err := tx.Create(&balance).Error; err != nil {
						result.FailedRows++
						result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to create stock balance: %v", lineNum, err))
						continue
					}
				} else {
					result.FailedRows++
					result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to query stock balance: %v", lineNum, err))
					continue
				}
			}
			systemQty = balance.OnHandQty
			initialBalances[balanceKey] = systemQty
			balanceObjects[balanceKey] = &balance
			stockBalance = &balance
		}

		physicalQty := qty
		diff := physicalQty - systemQty

		// Tidak ada perubahan stok
		if diff == 0 {
			result.SuccessRows++
			continue
		}

		// Note berisi informasi system vs physical (dipakai juga oleh endpoint list adjustment)
		adjustNote := fmt.Sprintf("System: %.2f, Physical: %.2f. %s", systemQty, physicalQty, note)

		if diff > 0 {
			// ADJUST_IN
			line := model.StockTransactionLine{
				FacilityID: facility.ID,
				SkuId:      sku.ID,
				Qty:        diff,
				UOM:        uom,
				Note:       adjustNote,
			}
			linesIn = append(linesIn, line)

			stockBalance.OnHandQty += diff
		} else {
			// ADJUST_OUT
			absDiff := -diff
			if stockBalance.OnHandQty < absDiff {
				result.FailedRows++
				result.Errors = append(result.Errors, fmt.Sprintf("Line %d: insufficient stock for adjustment: available %.2f, physical %.2f", lineNum, stockBalance.OnHandQty, physicalQty))
				continue
			}

			line := model.StockTransactionLine{
				FacilityID: facility.ID,
				SkuId:      sku.ID,
				Qty:        absDiff,
				UOM:        uom,
				Note:       adjustNote,
			}
			linesOut = append(linesOut, line)

			stockBalance.OnHandQty -= absDiff
		}

		if err := tx.Save(stockBalance).Error; err != nil {
			result.FailedRows++
			result.Errors = append(result.Errors, fmt.Sprintf("Line %d: failed to update stock balance: %v", lineNum, err))
			continue
		}

		result.SuccessRows++
	}

	if result.SuccessRows == 0 {
		tx.Rollback()
		return result, errors.New("no rows were successfully imported")
	}

	// Buat transaksi ADJUST_IN jika ada
	var trxNoIn, trxNoOut string
	if len(linesIn) > 0 {
		trxNoIn = fmt.Sprintf("%s-%s-%d", model.TrxTypeAdjustIn, time.Now().Format("20060102"), time.Now().Unix()%100000)
		stIn := model.StockTransaction{
			CompanyID:      companyID,
			TrxNo:          trxNoIn,
			TrxType:        model.TrxTypeAdjustIn,
			TrxDate:        time.Now(),
			ReferenceNo:    "CSV Import",
			ReferenceType:  "CSV",
			Note:           "Imported from CSV file (ADJUST_IN)",
			IdempotencyKey: uuid.NewString(), // Unique per import run to avoid duplicate idempotency
			CreatedBy:      userID,
		}
		if err := tx.Create(&stIn).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create ADJUST_IN transaction: %w", err)
		}

		for i := range linesIn {
			linesIn[i].TransactionID = stIn.ID
		}
		if err := tx.Create(&linesIn).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create ADJUST_IN lines: %w", err)
		}
	}

	// Buat transaksi ADJUST_OUT jika ada
	if len(linesOut) > 0 {
		trxNoOut = fmt.Sprintf("%s-%s-%d", model.TrxTypeAdjustOut, time.Now().Format("20060102"), time.Now().Unix()%100000+1)
		stOut := model.StockTransaction{
			CompanyID:      companyID,
			TrxNo:          trxNoOut,
			TrxType:        model.TrxTypeAdjustOut,
			TrxDate:        time.Now(),
			ReferenceNo:    "CSV Import",
			ReferenceType:  "CSV",
			Note:           "Imported from CSV file (ADJUST_OUT)",
			IdempotencyKey: uuid.NewString(), // Unique per import run to avoid duplicate idempotency
			CreatedBy:      userID,
		}
		if err := tx.Create(&stOut).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create ADJUST_OUT transaction: %w", err)
		}

		for i := range linesOut {
			linesOut[i].TransactionID = stOut.ID
		}
		if err := tx.Create(&linesOut).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create ADJUST_OUT lines: %w", err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Build success detail
	detail := fmt.Sprintf("Successfully imported %d rows out of %d total rows.", result.SuccessRows, result.TotalRows)
	if trxNoIn != "" {
		detail += fmt.Sprintf(" ADJUST_IN Transaction No: %s.", trxNoIn)
	}
	if trxNoOut != "" {
		detail += fmt.Sprintf(" ADJUST_OUT Transaction No: %s.", trxNoOut)
	}
	result.SuccessDetail = detail

	return result, nil
}

