package importdata

import (
	"context"
	"mime/multipart"

	"github.com/google/uuid"
)

type ImportService interface {
	ImportSKUAndFacilitySKU(ctx context.Context, companyID, userID uuid.UUID, file *multipart.FileHeader) (*ImportResult, error)
	ImportStockAdjustment(ctx context.Context, companyID, userID uuid.UUID, file *multipart.FileHeader) (*ImportResult, error)
}

type ImportResult struct {
	TotalRows     int         `json:"total_rows"`
	SuccessRows   int         `json:"success_rows"`
	FailedRows    int         `json:"failed_rows"`
	Errors        []string    `json:"errors,omitempty"`
	SuccessDetail string      `json:"success_detail,omitempty"`
	RowReports    []RowReport `json:"row_reports,omitempty"`
}

type RowReport struct {
	RowNumber int    `json:"row_number"`
	Code      string `json:"code"`
	Status    string `json:"status"` // "success" or "failed"
	Reason    string `json:"reason,omitempty"`
}
