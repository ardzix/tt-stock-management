package sku

import (
	"StockManagementServer/pkg/helper"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type SKUHandler struct {
	service  SKUService
	validate *validator.Validate
}

// NewSKUHandler creates a new SKU handler
func NewSKUHandler(service SKUService) *SKUHandler {
	return &SKUHandler{
		service:  service,
		validate: validator.New(),
	}
}

// Create godoc
// @Summary Create a new SKU
// @Description Create a new Stock Keeping Unit
// @Tags SKU
// @Accept json
// @Produce json
// @Param request body CreateSKURequest true "SKU data"
// @Success 201 {object} helper.Response{data=SKUResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/skus [post]
func (h *SKUHandler) Create(c *fiber.Ctx) error {
	var req CreateSKURequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	result, err := h.service.Create(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "SKU created successfully", result)
}

// GetByID godoc
// @Summary Get SKU by ID
// @Description Get details of a specific SKU
// @Tags SKU
// @Produce json
// @Param id path string true "SKU ID"
// @Success 200 {object} helper.Response{data=SKUResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/skus/{id} [get]
func (h *SKUHandler) GetByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid SKU ID")
	}

	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if err.Error() == "SKU not found" {
			return helper.SendNotFound(c, "SKU not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "SKU retrieved successfully", result)
}

// List godoc
// @Summary List all SKUs
// @Description Get a paginated list of SKUs
// @Tags SKU
// @Produce json
// @Param search query string false "Search by SKU code or name"
// @Param status query string false "Filter by status (active/inactive)"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListSKUResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/skus [get]
func (h *SKUHandler) List(c *fiber.Ctx) error {
	var req ListSKURequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.List(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "SKUs retrieved successfully", result)
}

// Update godoc
// @Summary Update an SKU
// @Description Update an existing SKU
// @Tags SKU
// @Accept json
// @Produce json
// @Param id path string true "SKU ID"
// @Param request body UpdateSKURequest true "Updated SKU data"
// @Success 200 {object} helper.Response{data=SKUResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/skus/{id} [put]
func (h *SKUHandler) Update(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid SKU ID")
	}

	var req UpdateSKURequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	result, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		if err.Error() == "SKU not found" {
			return helper.SendNotFound(c, "SKU not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "SKU updated successfully", result)
}

// Delete godoc
// @Summary Delete an SKU
// @Description Delete an SKU (only if no stock exists)
// @Tags SKU
// @Produce json
// @Param id path string true "SKU ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/skus/{id} [delete]
func (h *SKUHandler) Delete(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid SKU ID")
	}

	// Get company ID from context
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	err = h.service.Delete(c.Context(), id, companyID)
	if err != nil {
		if err.Error() == "SKU not found" {
			return helper.SendNotFound(c, "SKU not found")
		}
		if err.Error() == "cannot delete SKU with existing stock" {
			return helper.SendBadRequest(c, "Cannot delete SKU with existing stock")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "SKU deleted successfully", nil)
}
