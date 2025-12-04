package stock

import (
	"StockManagementServer/internal/model"
	facility_sku "StockManagementServer/internal/features/facility_sku"
	"StockManagementServer/internal/features/vehicle"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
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

	// Validate transaction type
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

		line := model.StockTransactionLine{
			FacilityID: facilityID,
			SkuId:      skuID,
			Qty:        lineReq.Qty,
			UOM:        lineReq.UOM,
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
			balance.OnHandQty += lineReq.Qty
		} else {
			// Check if sufficient stock for outbound
			if balance.OnHandQty < lineReq.Qty {
				tx.Rollback()
				return nil, fmt.Errorf("insufficient stock for facility SKU %s: available %.2f, requested %.2f",
					lineReq.FacilitySKUID, balance.OnHandQty, lineReq.Qty)
			}
			balance.OnHandQty -= lineReq.Qty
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
