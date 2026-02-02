package stock

import (
	"StockManagementServer/pkg/helper"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type StockHandler struct {
	service  StockService
	validate *validator.Validate
}

func NewStockHandler(service StockService) *StockHandler {
	return &StockHandler{
		service:  service,
		validate: validator.New(),
	}
}

// CreateTransaction godoc
// @Summary Create stock transaction
// @Description Create a new stock transaction (IN/OUT/ADJUST). Purpose can be: Sparepart, Transfer, Consumption, Other. Vehicle can be specified either by vehicle_id (FK to vehicles table) or vehicle_text (free text), both are optional.
// @Tags Stock Transaction
// @Accept json
// @Produce json
// @Param X-Idempotency-Key header string false "Idempotency key for safe retries"
// @Param request body CreateStockTransactionRequest true "Transaction data"
// @Success 201 {object} helper.Response{data=StockTransactionResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/transactions [post]
func (h *StockHandler) CreateTransaction(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, fmt.Sprintf("Unauthorized: %s", err.Error()))
	}

	userID, err := helper.GetUserIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, fmt.Sprintf("Unauthorized: %s", err.Error()))
	}

	var req CreateStockTransactionRequest
	if err := c.BodyParser(&req); err != nil {
		fmt.Printf("DEBUG CreateTransaction: BodyParser error: %v\n", err)
		return helper.SendBadRequest(c, fmt.Sprintf("Invalid request body: %s", err.Error()))
	}

	// Debug: Log original TrxType value before normalization
	fmt.Printf("DEBUG CreateTransaction: Original TrxType: [%s] (len=%d)\n", req.TrxType, len(req.TrxType))

	// Normalize TrxType: trim whitespace and convert to uppercase
	// This prevents issues with whitespace or case differences between environments
	originalTrxType := req.TrxType
	req.TrxType = strings.TrimSpace(strings.ToUpper(req.TrxType))

	// Debug: Log normalized TrxType value
	fmt.Printf("DEBUG CreateTransaction: Normalized TrxType: [%s] (len=%d)\n", req.TrxType, len(req.TrxType))

	// Validate TrxType before struct validation for clearer error message
	if req.TrxType != "" {
		validTypes := map[string]bool{
			"IN":         true,
			"OUT":        true,
			"ADJUST":     true,
			"ADJUST_IN":  true,
			"ADJUST_OUT": true,
		}
		if !validTypes[req.TrxType] {
			return helper.SendBadRequest(c, fmt.Sprintf("trx_type must be one of: IN, OUT, ADJUST, ADJUST_IN, ADJUST_OUT (got: %s, original: %s)", req.TrxType, originalTrxType))
		}
	}

	// Validate struct - this should pass if normalization worked correctly
	if err := h.validate.Struct(&req); err != nil {
		// Log validation error for debugging
		fmt.Printf("DEBUG CreateTransaction: Validation error after normalization: %v\n", err)
		fmt.Printf("DEBUG CreateTransaction: TrxType value at validation: [%s] (len=%d)\n", req.TrxType, len(req.TrxType))
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	// Validate qty based on transaction type
	// For ADJUST: qty can be 0 (physical count can be 0)
	// For IN/OUT/ADJUST_IN/ADJUST_OUT: qty must be > 0
	for i, line := range req.Lines {
		if line.Qty == nil {
			return helper.SendBadRequest(c, fmt.Sprintf("qty is required (line %d)", i+1))
		}
		// Check if qty is negative
		if *line.Qty < 0 {
			return helper.SendBadRequest(c, fmt.Sprintf("qty cannot be negative (line %d)", i+1))
		}
		// For non-ADJUST types, qty must be > 0
		if req.TrxType != "ADJUST" && *line.Qty <= 0 {
			return helper.SendBadRequest(c, fmt.Sprintf("qty must be greater than 0 for transaction type %s (line %d)", req.TrxType, i+1))
		}
	}

	idempotencyKey := c.Get("X-Idempotency-Key", "")

	result, err := h.service.CreateTransaction(c.Context(), companyID, userID, &req, idempotencyKey)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "Transaction created successfully", result)
}

// GetTransactionByID godoc
// @Summary Get transaction by ID
// @Description Get details of a stock transaction
// @Tags Stock Transaction
// @Produce json
// @Param id path string true "Transaction ID"
// @Success 200 {object} helper.Response{data=StockTransactionResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/transactions/{id} [get]
func (h *StockHandler) GetTransactionByID(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid transaction ID")
	}

	result, err := h.service.GetTransactionByID(c.Context(), id, companyID)
	if err != nil {
		if err.Error() == "transaction not found" {
			return helper.SendNotFound(c, "Transaction not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Transaction retrieved successfully", result)
}

// ListTransactions godoc
// @Summary List stock transactions
// @Description Get a paginated list of stock transactions
// @Tags Stock Transaction
// @Produce json
// @Param trx_type query string false "Filter by transaction type"
// @Param date_from query string false "Filter from date (YYYY-MM-DD)"
// @Param date_to query string false "Filter to date (YYYY-MM-DD)"
// @Param facility_id query string false "Filter by facility"
// @Param sku_id query string false "Filter by SKU"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListStockTransactionResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/transactions [get]
func (h *StockHandler) ListTransactions(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	var req ListStockTransactionRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListTransactions(c.Context(), companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Transactions retrieved successfully", result)
}

// ListOnHandStock godoc
// @Summary List on-hand stock
// @Description Get current stock balance across facilities with detailed information including SKU code, name, category, warehouse, quantity, unit of measure, min/max stock, status, and last movement date
// @Tags Stock Balance
// @Produce json
// @Param facility_id query string false "Filter by facility"
// @Param sku_id query string false "Filter by SKU"
// @Param status query string false "Filter by status (optimal/low/out_of_stock/overstock), comma-separated for multiple"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListOnHandStockResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/on-hand [get]
func (h *StockHandler) ListOnHandStock(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	var req OnHandStockRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListOnHandStock(c.Context(), companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Stock balance retrieved successfully", result)
}

// DownloadOnHandStock godoc
// @Summary Download on-hand stock as Excel
// @Description Download current stock balance as Excel file with the same filters as list endpoint
// @Tags Stock Balance
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param facility_id query string false "Filter by facility"
// @Param sku_id query string false "Filter by SKU"
// @Param status query string false "Filter by status (optimal/low/out_of_stock/overstock), comma-separated for multiple"
// @Success 200 {file} application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/on-hand/download [get]
func (h *StockHandler) DownloadOnHandStock(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	var req OnHandStockRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	// Set limit to a large number to get all data for export
	req.Limit = 10000
	req.Page = 1

	result, err := h.service.ListOnHandStock(c.Context(), companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	// Create Excel file
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Error closing Excel file: %v\n", err)
		}
	}()

	sheetName := "Stock On Hand"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return helper.SendInternalServerError(c, "Failed to create Excel sheet")
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1")

	// Set headers
	headers := []string{"SKU Code", "SKU Name", "Category", "Warehouse", "On Hand Qty", "Unit", "Min Stock", "Max Stock", "Status", "Last Movement", "Facility Name"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}

	// Style header row
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	if err == nil {
		f.SetCellStyle(sheetName, "A1", fmt.Sprintf("%c1", 'A'+len(headers)-1), headerStyle)
	}

	// Write data
	for i, item := range result.Data {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item.SKUCode)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item.SKUName)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), item.Category)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), item.Warehouse)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), item.OnHandQty)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), item.UnitOfMeasure)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), item.MinStock)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), item.MaxStock)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), item.Status)
		if item.LastMovement != nil {
			f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), item.LastMovement.Format("2006-01-02 15:04:05"))
		}
		f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), item.FacilityName)
	}

	// Auto-fit columns
	for i := 0; i < len(headers); i++ {
		col := string(rune('A' + i))
		f.SetColWidth(sheetName, col, col, 15)
	}

	// Set response headers
	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("stock_on_hand_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	// Write Excel file to response
	if err := f.Write(c.Response().BodyWriter()); err != nil {
		return helper.SendInternalServerError(c, "Failed to write Excel file")
	}

	return nil
}

// ListAdjustments godoc
// @Summary List stock adjustments
// @Description Get adjustment transactions (ADJUST_IN/ADJUST_OUT), optionally filtered by facility_sku or facility. Includes before/after stock if available in notes
// @Tags Stock Transaction
// @Produce json
// @Param facility_sku_id query string false "Filter by Facility SKU ID" format(uuid)
// @Param facility_id query string false "Filter by Facility ID" format(uuid)
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListStockAdjustmentResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/adjustments [get]
func (h *StockHandler) ListAdjustments(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	var req ListStockAdjustmentRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	result, err := h.service.ListAdjustments(c.Context(), companyID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid facility_sku_id") || strings.Contains(err.Error(), "facility_sku") {
			return helper.SendBadRequest(c, err.Error())
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Adjustments retrieved successfully", result)
}

// UploadAttachments godoc
// @Summary Upload attachments for a stock transaction
// @Description Upload one or more files (images, PDF, etc.) as attachments for a stock transaction
// @Tags Stock Transaction
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Transaction ID"
// @Param files formData file true "Attachment files (can be multiple)"
// @Success 200 {object} helper.Response{data=[]StockTransactionAttachmentResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/transactions/{id}/attachments [post]
func (h *StockHandler) UploadAttachments(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}
	userID, err := helper.GetUserIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("id")
	transactionID, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid transaction ID")
	}

	form, err := c.MultipartForm()
	if err != nil {
		return helper.SendBadRequest(c, "Invalid multipart form data")
	}

	files := form.File["files"]
	if len(files) == 0 {
		return helper.SendBadRequest(c, "At least one file is required")
	}

	result, err := h.service.UploadAttachments(c.Context(), companyID, userID, transactionID, files)
	if err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Attachments uploaded successfully", result)
}

// ListAttachments godoc
// @Summary List attachments for a stock transaction
// @Description Get metadata of all attachments for a stock transaction
// @Tags Stock Transaction
// @Produce json
// @Param id path string true "Transaction ID"
// @Success 200 {object} helper.Response{data=[]StockTransactionAttachmentResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/transactions/{id}/attachments [get]
func (h *StockHandler) ListAttachments(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("id")
	transactionID, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid transaction ID")
	}

	result, err := h.service.ListAttachments(c.Context(), companyID, transactionID)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Attachments retrieved successfully", result)
}

// GetAttachmentURL godoc
// @Summary Get download URL for an attachment
// @Description Get a temporary download URL for a specific attachment
// @Tags Stock Transaction
// @Produce json
// @Param attachment_id path string true "Attachment ID"
// @Success 200 {object} helper.Response{data=StockTransactionAttachmentResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/stock/attachments/{attachment_id} [get]
func (h *StockHandler) GetAttachmentURL(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("attachment_id")
	attachmentID, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid attachment ID")
	}

	content, err := h.service.GetAttachmentContent(c.Context(), companyID, attachmentID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return helper.SendNotFound(c, err.Error())
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Attachment URL generated successfully", content.Metadata)
}