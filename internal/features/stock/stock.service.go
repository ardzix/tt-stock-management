package stock

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type stockService struct {
	repo StockRepository
}

func NewStockService(repo StockRepository) StockService {
	return &stockService{repo: repo}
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
		TrxDate:        req.TrxDate,
		ReferenceNo:    req.ReferenceNo,
		ReferenceType:  req.ReferenceType,
		Note:           req.Note,
		IdempotencyKey: idempotencyKey,
		CreatedBy:      userID,
	}

	// Create lines
	lines := make([]model.StockTransactionLine, 0, len(req.Lines))
	for _, lineReq := range req.Lines {
		facilityID, err := uuid.Parse(lineReq.FacilityID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("invalid facility ID: %s", lineReq.FacilityID)
		}

		skuID, err := uuid.Parse(lineReq.SKUID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("invalid SKU ID: %s", lineReq.SKUID)
		}

		line := model.StockTransactionLine{
			FacilityID: facilityID,
			SKUID:      skuID,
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
				return nil, fmt.Errorf("insufficient stock for SKU %s in facility %s: available %.2f, requested %.2f",
					lineReq.SKUID, lineReq.FacilityID, balance.OnHandQty, lineReq.Qty)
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
	for _, st := range transactions {
		responses = append(responses, *ToStockTransactionResponse(&st))
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &ListStockTransactionResponse{
		Data:       responses,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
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
