package stock

import (
	"StockManagementServer/internal/model"
	"context"
	"mime/multipart"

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

	// Attachments
	CreateAttachments(ctx context.Context, attachments []model.StockTransactionAttachment) error
	ListAttachmentsByTransactionID(ctx context.Context, transactionID uuid.UUID, companyID uuid.UUID) ([]model.StockTransactionAttachment, error)
	FindAttachmentByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.StockTransactionAttachment, error)

	BeginTx(ctx context.Context) *gorm.DB
}

type StockService interface {
	CreateTransaction(ctx context.Context, companyID, userID uuid.UUID, req *CreateStockTransactionRequest, idempotencyKey string) (*StockTransactionResponse, error)
	GetTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*StockTransactionResponse, error)
	ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) (*ListStockTransactionResponse, error)
	ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) (*ListOnHandStockResponse, error)
	ListAdjustments(ctx context.Context, companyID uuid.UUID, req *ListStockAdjustmentRequest) (*ListStockAdjustmentResponse, error)

	// Attachments
	UploadAttachments(ctx context.Context, companyID, userID, transactionID uuid.UUID, files []*multipart.FileHeader) ([]StockTransactionAttachmentResponse, error)
	ListAttachments(ctx context.Context, companyID, transactionID uuid.UUID) ([]StockTransactionAttachmentResponse, error)
	GetAttachmentContent(ctx context.Context, companyID uuid.UUID, attachmentID uuid.UUID) (*StockTransactionAttachmentContent, error)
}
