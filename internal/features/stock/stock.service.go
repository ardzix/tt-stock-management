package stock

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	facility_sku "StockManagementServer/internal/features/facility_sku"
	"StockManagementServer/internal/features/vehicle"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"mime/multipart"
)

type stockService struct {
	repo            StockRepository
	facilitySKURepo facility_sku.FacilitySKURepository
	vehicleRepo     vehicle.VehicleRepository
}

func NewStockService(repo StockRepository, facilitySKURepo facility_sku.FacilitySKURepository, vehicleRepo vehicle.VehicleRepository) StockService {
	return &stockService{
		repo:            repo,
		facilitySKURepo: facilitySKURepo,
		vehicleRepo:     vehicleRepo,
	}
}

func (s *stockService) handleAdjustTransaction(ctx context.Context, companyID, userID uuid.UUID, req *CreateStockTransactionRequest, idempotencyKey string, trxDate time.Time, vehicleID *uuid.UUID, vehicleText string) (*StockTransactionResponse, error) {

	// Begin transaction
	tx := s.repo.BeginTx(ctx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Process each line to calculate adjustment
	// Use map to track initial balances per facility_id + sku_id to avoid double-counting
	initialBalances := make(map[string]float64) // key: "facilityID:skuID"
	
	adjustmentLines := make([]struct {
		facilityID uuid.UUID
		skuID      uuid.UUID
		trxType    string
		qty        float64
		uom        string
		note       string
	}, 0)

	for _, lineReq := range req.Lines {
		// Parse facility_sku_id
		facilitySKUID, err := uuid.Parse(lineReq.FacilitySKUID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("invalid facility SKU ID: %s", lineReq.FacilitySKUID)
		}

		// Get facility_sku to retrieve facility_id and sku_id
		facilitySKU, err := s.facilitySKURepo.FindByID(ctx, facilitySKUID, companyID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to find facility SKU: %w", err)
		}
		if facilitySKU == nil {
			tx.Rollback()
			return nil, fmt.Errorf("facility SKU not found: %s", lineReq.FacilitySKUID)
		}

		// Verify facility_sku belongs to the active company
		if facilitySKU.CompanyID != companyID {
			tx.Rollback()
			return nil, fmt.Errorf("facility SKU does not belong to your active company")
		}

		// Extract facility_id and sku_id from facility_sku
		facilityID := facilitySKU.FacilityID
		skuID := facilitySKU.SkuId

		// Get current on-hand stock (with lock)
		// Use map to ensure we only get balance once per facility_id + sku_id combination
		balanceKey := fmt.Sprintf("%s:%s", facilityID.String(), skuID.String())
		var systemQty float64
		if initialQty, exists := initialBalances[balanceKey]; exists {
			// Already fetched for this combination, use cached value
			systemQty = initialQty
		} else {
			// First time seeing this combination, fetch and cache
			balance, err := s.repo.GetOrCreateBalance(ctx, tx, companyID, facilityID, skuID)
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("failed to get balance: %w", err)
			}
			systemQty = balance.OnHandQty
			initialBalances[balanceKey] = systemQty
		}

		// Calculate difference
		// For ADJUST, qty is interpreted as physical stock count
		if lineReq.Qty == nil {
			tx.Rollback()
			return nil, fmt.Errorf("qty is required")
		}
		physicalQty := *lineReq.Qty
		diff := physicalQty - systemQty

		// Skip if no difference
		if diff == 0 {
			continue
		}

		// Determine transaction type and quantity
		var trxType string
		var qty float64
		if diff > 0 {
			trxType = model.TrxTypeAdjustIn
			qty = diff
		} else {
			trxType = model.TrxTypeAdjustOut
			qty = -diff // Make it positive
		}

		// Get UOM from request, or fallback to SKU.Unit if not provided
		uom := lineReq.UOM
		if uom == "" {
			// Load SKU if not already loaded (only if not deleted)
			if facilitySKU.SKU == nil {
				var sku model.SKU
				db := config.GetDBConnection()
				if err := db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", skuID).First(&sku).Error; err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("failed to load SKU for UOM: %w", err)
				}
				facilitySKU.SKU = &sku
			}
			if facilitySKU.SKU != nil && facilitySKU.SKU.Unit != "" {
				uom = facilitySKU.SKU.Unit
			} else {
				tx.Rollback()
				return nil, fmt.Errorf("SKU does not have a unit defined")
			}
		}

		adjustmentLines = append(adjustmentLines, struct {
			facilityID uuid.UUID
			skuID      uuid.UUID
			trxType    string
			qty        float64
			uom        string
			note       string
		}{
			facilityID: facilityID,
			skuID:      skuID,
			trxType:    trxType,
			qty:        qty,
			uom:        uom,
			note:       fmt.Sprintf("System: %.2f, Physical: %.2f. %s", systemQty, physicalQty, lineReq.Note),
		})
	}

	// If no adjustments needed, return success with empty transaction
	if len(adjustmentLines) == 0 {
		tx.Commit()
		return &StockTransactionResponse{
			ID:      uuid.New(),
			TrxNo:   fmt.Sprintf("ADJ-%s-%d", time.Now().Format("20060102"), time.Now().Unix()%100000),
			TrxType: "ADJUST",
			Note:    "No adjustments needed - all physical counts match system",
		}, nil
	}

	// Separate lines by type
	var adjustInLines []struct {
		facilityID uuid.UUID
		skuID      uuid.UUID
		trxType    string
		qty        float64
		uom        string
		note       string
	}
	var adjustOutLines []struct {
		facilityID uuid.UUID
		skuID      uuid.UUID
		trxType    string
		qty        float64
		uom        string
		note       string
	}

	for _, adjLine := range adjustmentLines {
		if adjLine.trxType == model.TrxTypeAdjustIn {
			adjustInLines = append(adjustInLines, adjLine)
		} else {
			adjustOutLines = append(adjustOutLines, adjLine)
		}
	}

	// Process ADJUST_IN lines
	linesIn := make([]model.StockTransactionLine, 0)
	for _, adjLine := range adjustInLines {
		line := model.StockTransactionLine{
			FacilityID: adjLine.facilityID,
			SkuId:      adjLine.skuID,
			Qty:        adjLine.qty,
			UOM:        adjLine.uom,
			Note:       adjLine.note,
		}
		linesIn = append(linesIn, line)

		// Update balance - reload with lock to get latest value
		balance, err := s.repo.GetOrCreateBalance(ctx, tx, companyID, adjLine.facilityID, adjLine.skuID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to get balance: %w", err)
		}
		// Add adjustment quantity
		balance.OnHandQty += adjLine.qty
		if err := s.repo.UpdateBalance(ctx, tx, balance); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update balance: %w", err)
		}
	}

	// Process ADJUST_OUT lines
	linesOut := make([]model.StockTransactionLine, 0)
	for _, adjLine := range adjustOutLines {
		line := model.StockTransactionLine{
			FacilityID: adjLine.facilityID,
			SkuId:      adjLine.skuID,
			Qty:        adjLine.qty,
			UOM:        adjLine.uom,
			Note:       adjLine.note,
		}
		linesOut = append(linesOut, line)

		// Update balance - reload with lock to get latest value
		balance, err := s.repo.GetOrCreateBalance(ctx, tx, companyID, adjLine.facilityID, adjLine.skuID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to get balance: %w", err)
		}
		// Check if sufficient stock for outbound
		if balance.OnHandQty < adjLine.qty {
			tx.Rollback()
			return nil, fmt.Errorf("insufficient stock for adjustment: available %.2f, requested %.2f",
				balance.OnHandQty, adjLine.qty)
		}
		// Subtract adjustment quantity
		balance.OnHandQty -= adjLine.qty
		if err := s.repo.UpdateBalance(ctx, tx, balance); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update balance: %w", err)
		}
	}

	// Create and save transactions
	var mainTransaction *model.StockTransaction

	// Create ADJUST_IN transaction if needed
	if len(linesIn) > 0 {
		trxNoIn := fmt.Sprintf("%s-%s-%d", model.TrxTypeAdjustIn, time.Now().Format("20060102"), time.Now().Unix()%100000)
		stIn := &model.StockTransaction{
			CompanyID:      companyID,
			TrxNo:          trxNoIn,
			TrxType:        model.TrxTypeAdjustIn,
			TrxDate:        trxDate,
			ReferenceNo:    req.ReferenceNo,
			ReferenceType:  req.ReferenceType,
			Purpose:        req.Purpose,
			Endpoint:       req.Endpoint,
			VehicleID:      vehicleID,
			VehicleText:    vehicleText,
			Note:           req.Note,
			IdempotencyKey: idempotencyKey,
			CreatedBy:      userID,
		}
		if err := s.repo.CreateTransaction(ctx, tx, stIn, linesIn); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create ADJUST_IN transaction: %w", err)
		}
		mainTransaction = stIn
	}

	// Create ADJUST_OUT transaction if needed
	if len(linesOut) > 0 {
		trxNoOut := fmt.Sprintf("%s-%s-%d", model.TrxTypeAdjustOut, time.Now().Format("20060102"), time.Now().Unix()%100000+1)
		stOut := &model.StockTransaction{
			CompanyID:      companyID,
			TrxNo:          trxNoOut,
			TrxType:        model.TrxTypeAdjustOut,
			TrxDate:        trxDate,
			ReferenceNo:    req.ReferenceNo,
			ReferenceType:  req.ReferenceType,
			Purpose:        req.Purpose,
			Endpoint:       req.Endpoint,
			VehicleID:      vehicleID,
			VehicleText:    vehicleText,
			Note:           req.Note,
			IdempotencyKey: idempotencyKey,
			CreatedBy:      userID,
		}
		if err := s.repo.CreateTransaction(ctx, tx, stOut, linesOut); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create ADJUST_OUT transaction: %w", err)
		}
		// Use ADJUST_OUT as main if no ADJUST_IN
		if mainTransaction == nil {
			mainTransaction = stOut
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Reload main transaction with relations
	reloaded, err := s.repo.FindTransactionByID(ctx, mainTransaction.ID, companyID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload transaction: %w", err)
	}

	return ToStockTransactionResponse(reloaded), nil
}

func (s *stockService) CreateTransaction(ctx context.Context, companyID, userID uuid.UUID, req *CreateStockTransactionRequest, idempotencyKey string) (*StockTransactionResponse, error) {
	// Check idempotency
	if idempotencyKey != "" {
		existing, err := s.repo.FindByIdempotencyKey(ctx, idempotencyKey, companyID)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return ToStockTransactionResponse(existing), nil
		}
	}

		// Generate transaction number
		trxNo := fmt.Sprintf("%s-%s-%d", req.TrxType, time.Now().Format("20060102"), time.Now().Unix()%100000)
		
		// Convert JSONDate to time.Time
		trxDate := req.TrxDate.Time()

	// Validate and set vehicle_id or vehicle_text if provided
	var vehicleID *uuid.UUID
	var vehicleText string
	
	if req.VehicleID != "" {
		// If vehicle_id is provided, use it (FK to vehicles table)
		parsedVehicleID, err := uuid.Parse(req.VehicleID)
		if err != nil {
			return nil, fmt.Errorf("invalid vehicle ID: %s", req.VehicleID)
		}
		
		// Validate vehicle exists and belongs to company
		vehicle, err := s.vehicleRepo.FindByID(ctx, parsedVehicleID, companyID)
		if err != nil {
			return nil, fmt.Errorf("failed to validate vehicle: %w", err)
		}
		if vehicle == nil {
			return nil, fmt.Errorf("vehicle not found or does not belong to your company")
		}
		
		vehicleID = &parsedVehicleID
	} else if req.VehicleText != "" {
		// If vehicle_id is not provided but vehicle_text is, use text (free text alternative)
		vehicleText = strings.TrimSpace(req.VehicleText)
		if vehicleText == "" {
			return nil, fmt.Errorf("vehicle_text cannot be empty if provided")
		}
	}

	// Handle ADJUST type - calculate difference from physical_qty
	if req.TrxType == "ADJUST" {
		return s.handleAdjustTransaction(ctx, companyID, userID, req, idempotencyKey, trxDate, vehicleID, vehicleText)
	}

	// Validate transaction type for IN/OUT/ADJUST_IN/ADJUST_OUT
	isInbound := false
	switch req.TrxType {
	case model.TrxTypeIn, model.TrxTypeAdjustIn:
		isInbound = true
	case model.TrxTypeOut, model.TrxTypeAdjustOut:
		isInbound = false
	default:
		return nil, errors.New("invalid transaction type")
	}

	// Begin transaction
	tx := s.repo.BeginTx(ctx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create stock transaction
	st := &model.StockTransaction{
		CompanyID:      companyID,
		TrxNo:          trxNo,
		TrxType:        req.TrxType,
		TrxDate:        trxDate,
		ReferenceNo:    req.ReferenceNo,
		ReferenceType:  req.ReferenceType,
		Purpose:        req.Purpose,
		Endpoint:       req.Endpoint,
		VehicleID:      vehicleID,
		VehicleText:    vehicleText,
		Note:           req.Note,
		IdempotencyKey: idempotencyKey,
		CreatedBy:      userID,
	}

	// Create lines
	lines := make([]model.StockTransactionLine, 0, len(req.Lines))
	for _, lineReq := range req.Lines {
		// Parse facility_sku_id
		facilitySKUID, err := uuid.Parse(lineReq.FacilitySKUID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("invalid facility SKU ID: %s", lineReq.FacilitySKUID)
		}

		// Get facility_sku to retrieve facility_id and sku_id
		facilitySKU, err := s.facilitySKURepo.FindByID(ctx, facilitySKUID, companyID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to find facility SKU: %w", err)
		}
		if facilitySKU == nil {
			tx.Rollback()
			return nil, fmt.Errorf("facility SKU not found: %s", lineReq.FacilitySKUID)
		}

		// Verify facility_sku belongs to the active company
		if facilitySKU.CompanyID != companyID {
			tx.Rollback()
			return nil, fmt.Errorf("facility SKU does not belong to your active company")
		}

		// Extract facility_id and sku_id from facility_sku
		facilityID := facilitySKU.FacilityID
		skuID := facilitySKU.SkuId

		// Validate qty: for IN/OUT/ADJUST_IN/ADJUST_OUT, qty must be > 0
		// (ADJUST type is handled separately in handleAdjustTransaction and can have qty = 0)
		if lineReq.Qty == nil {
			tx.Rollback()
			return nil, fmt.Errorf("qty is required")
		}
		if *lineReq.Qty <= 0 {
			tx.Rollback()
			return nil, fmt.Errorf("qty must be greater than 0 for transaction type %s", req.TrxType)
		}

		// Get UOM from request, or fallback to SKU.Unit if not provided
		uom := lineReq.UOM
		if uom == "" {
			// Load SKU if not already loaded (only if not deleted)
			if facilitySKU.SKU == nil {
				var sku model.SKU
				db := config.GetDBConnection()
				if err := db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", skuID).First(&sku).Error; err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("failed to load SKU for UOM: %w", err)
				}
				facilitySKU.SKU = &sku
			}
			if facilitySKU.SKU != nil && facilitySKU.SKU.Unit != "" {
				uom = facilitySKU.SKU.Unit
			} else {
				tx.Rollback()
				return nil, fmt.Errorf("UOM is required and SKU does not have a unit defined")
			}
		}

		line := model.StockTransactionLine{
			FacilityID: facilityID,
			SkuId:      skuID,
			Qty:        *lineReq.Qty,
			UOM:        uom,
			Note:       lineReq.Note,
		}
		lines = append(lines, line)

		// Update balance
		balance, err := s.repo.GetOrCreateBalance(ctx, tx, companyID, facilityID, skuID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to get balance: %w", err)
		}

		if isInbound {
			balance.OnHandQty += *lineReq.Qty
		} else {
			// Check if sufficient stock for outbound
			if balance.OnHandQty < *lineReq.Qty {
				tx.Rollback()
				return nil, fmt.Errorf("insufficient stock for facility SKU %s: available %.2f, requested %.2f",
					lineReq.FacilitySKUID, balance.OnHandQty, *lineReq.Qty)
			}
			balance.OnHandQty -= *lineReq.Qty
		}

		if err := s.repo.UpdateBalance(ctx, tx, balance); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update balance: %w", err)
		}
	}

	// Save transaction and lines
	if err := s.repo.CreateTransaction(ctx, tx, st, lines); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Reload with relations
	st, err := s.repo.FindTransactionByID(ctx, st.ID, companyID)
	if err != nil {
		return nil, err
	}

	return ToStockTransactionResponse(st), nil
}

// UploadAttachments uploads one or more files to S3 and stores their metadata as stock transaction attachments.
func (s *stockService) UploadAttachments(ctx context.Context, companyID, userID, transactionID uuid.UUID, files []*multipart.FileHeader) ([]StockTransactionAttachmentResponse, error) {
	// Ensure transaction exists and belongs to company
	trx, err := s.repo.FindTransactionByID(ctx, transactionID, companyID)
	if err != nil {
		return nil, err
	}
	if trx == nil {
		return nil, fmt.Errorf("transaction not found")
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no files uploaded")
	}

	// Load max size from env (in MB)
	maxSizeMBEnv := os.Getenv("STOCK_ATTACHMENT_MAX_SIZE_MB")
	var maxSizeBytes int64 = 0
	if maxSizeMBEnv != "" {
		if v, err := strconv.ParseInt(maxSizeMBEnv, 10, 64); err == nil && v > 0 {
			maxSizeBytes = v * 1024 * 1024
		}
	}

	awsClient := config.GetAwsClient()
	if awsClient == nil {
		return nil, fmt.Errorf("aws client is not initialized")
	}

	attachments := make([]model.StockTransactionAttachment, 0, len(files))
	responses := make([]StockTransactionAttachmentResponse, 0, len(files))

	for _, fh := range files {
		if fh == nil {
			continue
		}

		if maxSizeBytes > 0 && fh.Size > maxSizeBytes {
			return nil, fmt.Errorf("file %s is too large (max %d MB)", fh.Filename, maxSizeBytes/1024/1024)
		}

		// Upload to S3 in directory per company and transaction
		directory := fmt.Sprintf("stock_attachments/%s/%s", companyID.String(), transactionID.String())
		storagePath, _, err := awsClient.UploadFromMultipart(directory, fh)
		if err != nil {
			return nil, fmt.Errorf("failed to upload file %s: %w", fh.Filename, err)
		}

		contentType := fh.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		att := model.StockTransactionAttachment{
			TransactionID: transactionID,
			FileName:      fh.Filename,
			FileType:      contentType,
			FileSize:      fh.Size,
			StoragePath:   storagePath,
			StorageURL:    "",
			CreatedBy:     userID,
		}
		attachments = append(attachments, att)
	}

	if err := s.repo.CreateAttachments(ctx, attachments); err != nil {
		return nil, err
	}

	for _, a := range attachments {
		responses = append(responses, StockTransactionAttachmentResponse{
			ID:          a.ID,
			FileName:    a.FileName,
			FileType:    a.FileType,
			FileSize:    a.FileSize,
			StoragePath: a.StoragePath,
			StorageURL:  a.StorageURL,
			CreatedBy:   a.CreatedBy,
			CreatedAt:   a.CreatedAt,
		})
	}

	return responses, nil
}

func (s *stockService) ListAttachments(ctx context.Context, companyID, transactionID uuid.UUID) ([]StockTransactionAttachmentResponse, error) {
	attachments, err := s.repo.ListAttachmentsByTransactionID(ctx, transactionID, companyID)
	if err != nil {
		return nil, err
	}

	responses := make([]StockTransactionAttachmentResponse, 0, len(attachments))
	for _, a := range attachments {
		// Always generate a temporary URL so private buckets still work
		url, err := config.GenerateFileUrl(a.StoragePath)
		if err != nil {
			return nil, fmt.Errorf("failed to generate file URL: %w", err)
		}

		responses = append(responses, StockTransactionAttachmentResponse{
			ID:          a.ID,
			FileName:    a.FileName,
			FileType:    a.FileType,
			FileSize:    a.FileSize,
			StoragePath: a.StoragePath,
			StorageURL:  url,
			CreatedBy:   a.CreatedBy,
			CreatedAt:   a.CreatedAt,
		})
	}
	return responses, nil
}

func (s *stockService) GetAttachmentContent(ctx context.Context, companyID uuid.UUID, attachmentID uuid.UUID) (*StockTransactionAttachmentContent, error) {
	att, err := s.repo.FindAttachmentByID(ctx, attachmentID, companyID)
	if err != nil {
		return nil, err
	}
	if att == nil {
		return nil, fmt.Errorf("attachment not found")
	}

	// Always generate fresh presigned URL from StoragePath
	url, err := config.GenerateFileUrl(att.StoragePath)
	if err != nil {
		return nil, fmt.Errorf("failed to generate file URL: %w", err)
	}

	meta := StockTransactionAttachmentResponse{
		ID:          att.ID,
		FileName:    att.FileName,
		FileType:    att.FileType,
		FileSize:    att.FileSize,
		StoragePath: att.StoragePath,
		StorageURL:  url,
		CreatedBy:   att.CreatedBy,
		CreatedAt:   att.CreatedAt,
	}

	return &StockTransactionAttachmentContent{Metadata: meta}, nil
}

func (s *stockService) GetTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*StockTransactionResponse, error) {
	st, err := s.repo.FindTransactionByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, errors.New("transaction not found")
	}

	return ToStockTransactionResponse(st), nil
}

func (s *stockService) ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) (*ListStockTransactionResponse, error) {
	transactions, total, err := s.repo.ListTransactions(ctx, companyID, req)
	if err != nil {
		return nil, err
	}

	responses := make([]StockTransactionResponse, 0, len(transactions))
	var totalIn float64
	var totalOut float64

	for _, st := range transactions {
		// accumulate totals based on transaction type and line quantities
		for _, line := range st.Lines {
			switch st.TrxType {
			case model.TrxTypeIn, model.TrxTypeAdjustIn:
				totalIn += line.Qty
			case model.TrxTypeOut, model.TrxTypeAdjustOut:
				totalOut += line.Qty
			}
		}

		responses = append(responses, *ToStockTransactionResponse(&st))
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &ListStockTransactionResponse{
		Data:             responses,
		Total:            total,
		Page:             req.Page,
		Limit:            req.Limit,
		TotalPages:       totalPages,
		TotalIn:          totalIn,
		TotalOut:         totalOut,
		TotalInHandStock: totalIn - totalOut,
	}, nil
}

func (s *stockService) ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) (*ListOnHandStockResponse, error) {
	results, total, err := s.repo.ListOnHandStock(ctx, companyID, req)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &ListOnHandStockResponse{
		Data:       results,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

func parseBeforeAfterFromNote(note string) (*float64, *float64) {
	re := regexp.MustCompile(`System:\s*([-+]?\d*\.?\d+)[^0-9]+Physical:\s*([-+]?\d*\.?\d+)`)
	matches := re.FindStringSubmatch(note)
	if len(matches) != 3 {
		return nil, nil
	}
	beforeVal, err1 := strconv.ParseFloat(matches[1], 64)
	afterVal, err2 := strconv.ParseFloat(matches[2], 64)
	if err1 != nil || err2 != nil {
		return nil, nil
	}
	return &beforeVal, &afterVal
}

func (s *stockService) ListAdjustments(ctx context.Context, companyID uuid.UUID, req *ListStockAdjustmentRequest) (*ListStockAdjustmentResponse, error) {
	var facilityID uuid.UUID
	var skuID uuid.UUID
	var facilitySKUID uuid.UUID

	// Optional filter by facility_sku_id
	if req.FacilitySKUID != "" {
		parsed, err := uuid.Parse(req.FacilitySKUID)
		if err != nil {
			return nil, fmt.Errorf("invalid facility_sku_id")
		}
		facilitySKUID = parsed

		// For company-level calls (companyID != uuid.Nil), ensure the facility_sku belongs to this company
		if companyID != uuid.Nil {
			facilitySKU, err := s.facilitySKURepo.FindByID(ctx, facilitySKUID, companyID)
			if err != nil {
				return nil, err
			}
			if facilitySKU == nil {
				return nil, fmt.Errorf("facility_sku not found")
			}
			if facilitySKU.CompanyID != companyID {
				return nil, fmt.Errorf("facility_sku does not belong to your active company")
			}
			facilityID = facilitySKU.FacilityID
			skuID = facilitySKU.SkuId
		}
	}

	// Optional filter by facility_id (independent from facility_sku)
	// This works for both company-level and superadmin endpoints.
	if facilityID == uuid.Nil && req.FacilityID != "" {
		parsed, err := uuid.Parse(req.FacilityID)
		if err != nil {
			return nil, fmt.Errorf("invalid facility_id")
		}
		facilityID = parsed
	}

	rows, total, err := s.repo.ListAdjustments(ctx, companyID, req, facilityID, skuID, facilitySKUID)
	if err != nil {
		return nil, err
	}

	// Resolve facility_sku_id for each row (batch query for efficiency)
	facilitySKUMap := make(map[string]uuid.UUID) // key: "facility_id:sku_id"
	if len(rows) > 0 {
		// Collect unique facility_id + sku_id combinations
		type facilitySKUKey struct {
			FacilityID uuid.UUID
			SkuID      uuid.UUID
		}
		keys := make(map[facilitySKUKey]bool)
		for _, row := range rows {
			facilityID, _ := uuid.Parse(row.FacilityID)
			skuID, _ := uuid.Parse(row.SKUID)
			if facilityID != uuid.Nil && skuID != uuid.Nil {
				keys[facilitySKUKey{FacilityID: facilityID, SkuID: skuID}] = true
			}
		}

		// Batch query facility_skus using IN with tuples
		if len(keys) > 0 {
			db := config.GetDBConnection()
			
			// Build list of tuples for IN clause
			var tuples []string
			var args []interface{}
			argIndex := 1
			for k := range keys {
				tuples = append(tuples, fmt.Sprintf("($%d, $%d)", argIndex, argIndex+1))
				args = append(args, k.FacilityID, k.SkuID)
				argIndex += 2
			}
			
			// First try to get active facility_skus
			var facilitySKUs []struct {
				ID         uuid.UUID `gorm:"column:id"`
				FacilityID uuid.UUID `gorm:"column:facility_id"`
				SkuID      uuid.UUID `gorm:"column:sku_id"`
			}
			
			query := fmt.Sprintf(`
				SELECT DISTINCT ON (facility_id, sku_id) id, facility_id, sku_id
				FROM facility_skus
				WHERE (facility_id, sku_id) IN (%s) AND deleted_at IS NULL
				ORDER BY facility_id, sku_id, created_at DESC
			`, strings.Join(tuples, ", "))
			
			err := db.WithContext(ctx).Raw(query, args...).Scan(&facilitySKUs).Error

			// If no active ones found, get any (including deleted)
			if err != nil || len(facilitySKUs) == 0 {
				query = fmt.Sprintf(`
					SELECT DISTINCT ON (facility_id, sku_id) id, facility_id, sku_id
					FROM facility_skus
					WHERE (facility_id, sku_id) IN (%s)
					ORDER BY facility_id, sku_id, created_at DESC
				`, strings.Join(tuples, ", "))
				db.WithContext(ctx).Raw(query, args...).Scan(&facilitySKUs)
			}

			// Build map
			for _, fs := range facilitySKUs {
				key := fmt.Sprintf("%s:%s", fs.FacilityID.String(), fs.SkuID.String())
				facilitySKUMap[key] = fs.ID
			}
		}
	}

	items := make([]StockAdjustmentItem, 0, len(rows))
	for _, row := range rows {
		before, after := parseBeforeAfterFromNote(row.Note)

		adjustment := row.Qty
		if row.TrxType == model.TrxTypeAdjustOut {
			adjustment = -row.Qty
		}

		nameParts := strings.TrimSpace(row.UserFirstName + " " + row.UserLastName)

		// Parse UUIDs from strings
		transactionID, _ := uuid.Parse(row.TransactionID)
		companyIDParsed, _ := uuid.Parse(row.CompanyID)
		facilityID, _ := uuid.Parse(row.FacilityID)
		skuID, _ := uuid.Parse(row.SKUID)
		userID, _ := uuid.Parse(row.UserID)

		// Resolve facility_sku_id
		if skuID == uuid.Nil {
			// This should not happen if query is correct, but handle it gracefully
			continue
		}
		
		key := fmt.Sprintf("%s:%s", facilityID.String(), skuID.String())
		facilitySKUID := facilitySKUMap[key]
		// If not found in map, try to find it directly (fallback)
		if facilitySKUID == uuid.Nil {
			var fsID uuid.UUID
			db := config.GetDBConnection()
			err := db.WithContext(ctx).Raw(`
				SELECT id FROM facility_skus 
				WHERE facility_id = $1 AND sku_id = $2 AND deleted_at IS NULL
				ORDER BY created_at DESC LIMIT 1
			`, facilityID, skuID).Scan(&fsID).Error
			if err == nil && fsID != uuid.Nil {
				facilitySKUID = fsID
			} else {
				// Try without deleted_at check
				db.WithContext(ctx).Raw(`
					SELECT id FROM facility_skus 
					WHERE facility_id = $1 AND sku_id = $2
					ORDER BY created_at DESC LIMIT 1
				`, facilityID, skuID).Scan(&fsID)
				if fsID != uuid.Nil {
					facilitySKUID = fsID
				}
			}
		}

		var company *AdjustmentCompany
		if companyIDParsed != uuid.Nil {
			company = &AdjustmentCompany{
				ID:   companyIDParsed,
				Name: row.CompanyName,
			}
		}

		item := StockAdjustmentItem{
			TransactionID: transactionID,
			TrxNo:         row.TrxNo,
			TrxType:       row.TrxType,
			TrxDate:       row.TrxDate,
			Company:       company,
			Facility: AdjustmentFacility{
				ID:   facilityID,
				Name: row.FacilityName,
			},
			FacilitySKU: AdjustmentFacilitySKU{
				ID:      facilitySKUID,
				SKUID:   skuID,
				SKUName: row.SKUName,
			},
			StockBefore: before,
			StockAfter:  after,
			Adjustment:  adjustment,
			Note:        row.Note,
			CreatedBy: AdjustmentUser{
				ID:        userID,
				Email:     row.UserEmail,
				FirstName: row.UserFirstName,
				LastName:  row.UserLastName,
				Name:      strings.TrimSpace(nameParts),
			},
		}
		items = append(items, item)
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &ListStockAdjustmentResponse{
		Data:       items,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}
