package stock

import (
	"StockManagementServer/pkg/helper"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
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
			return helper.SendBadRequest(c, fmt.Sprintf("trx_type must be one of: IN, OUT, ADJUST, ADJUST_IN, ADJUST_OUT (got: %s)", req.TrxType))
		}

		// qty is always required (for IN/OUT it's transaction qty, for ADJUST it's physical count)
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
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
// @Param status query string false "Filter by status (available/low/out_of_stock/overstock)"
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
