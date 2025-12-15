package stock

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StockRepository interface {
	CreateTransaction(ctx context.Context, tx *gorm.DB, st *model.StockTransaction, lines []model.StockTransactionLine) error
	FindTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.StockTransaction, error)
	FindByTrxNo(ctx context.Context, trxNo string, companyID uuid.UUID) (*model.StockTransaction, error)
	FindByIdempotencyKey(ctx context.Context, key string, companyID uuid.UUID) (*model.StockTransaction, error)
	ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) ([]model.StockTransaction, int64, error)
	ListAdjustments(ctx context.Context, companyID uuid.UUID, req *ListStockAdjustmentRequest, facilityID uuid.UUID, skuID uuid.UUID, facilitySKUID uuid.UUID) ([]AdjustmentRow, int64, error)

	GetOrCreateBalance(ctx context.Context, tx *gorm.DB, companyID, facilityID, skuID uuid.UUID) (*model.StockBalance, error)
	UpdateBalance(ctx context.Context, tx *gorm.DB, balance *model.StockBalance) error
	ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) ([]OnHandStockResponse, int64, error)

	BeginTx(ctx context.Context) *gorm.DB
}

type StockService interface {
	CreateTransaction(ctx context.Context, companyID, userID uuid.UUID, req *CreateStockTransactionRequest, idempotencyKey string) (*StockTransactionResponse, error)
	GetTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*StockTransactionResponse, error)
	ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) (*ListStockTransactionResponse, error)
	ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) (*ListOnHandStockResponse, error)
	ListAdjustments(ctx context.Context, companyID uuid.UUID, req *ListStockAdjustmentRequest) (*ListStockAdjustmentResponse, error)
}
