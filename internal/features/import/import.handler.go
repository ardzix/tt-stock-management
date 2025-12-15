package importdata

import (
	"StockManagementServer/pkg/helper"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type ImportHandler struct {
	service ImportService
}

func NewImportHandler(service ImportService) *ImportHandler {
	return &ImportHandler{service: service}
}

// ImportSKUAndFacilitySKU godoc
// @Summary Import SKU and Facility SKU from CSV
// @Description Import SKU and their facility assignments from a single CSV file
// @Tags Import
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "CSV file"
// @Success 200 {object} helper.Response{data=ImportResult}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/import/sku-facility-sku [post]
func (h *ImportHandler) ImportSKUAndFacilitySKU(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	userID, err := helper.GetUserIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		return helper.SendBadRequest(c, "File is required")
	}

	// Validate file type by extension (more reliable across browsers)
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".csv" {
		return helper.SendBadRequest(c, "File must be a CSV file with .csv extension")
	}

	result, err := h.service.ImportSKUAndFacilitySKU(c.Context(), companyID, userID, file)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Import completed", result)
}

// ImportStockAdjustment godoc
// @Summary Import Stock Adjustment from CSV
// @Description Import stock adjustments from CSV file
// @Tags Import
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "CSV file"
// @Success 200 {object} helper.Response{data=ImportResult}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/import/stock-adjustment [post]
func (h *ImportHandler) ImportStockAdjustment(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	userID, err := helper.GetUserIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		return helper.SendBadRequest(c, "File is required")
	}

	// Validate file type by extension (more reliable across browsers)
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".csv" {
		return helper.SendBadRequest(c, "File must be a CSV file with .csv extension")
	}

	result, err := h.service.ImportStockAdjustment(c.Context(), companyID, userID, file)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Import completed", result)
}

