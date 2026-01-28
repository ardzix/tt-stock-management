package facility_sku

import (
	"StockManagementServer/pkg/helper"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type FacilitySKUHandler struct {
	service  FacilitySKUService
	validate *validator.Validate
}

func NewFacilitySKUHandler(service FacilitySKUService) *FacilitySKUHandler {
	return &FacilitySKUHandler{
		service:  service,
		validate: validator.New(),
	}
}

// AssignSKU godoc
// @Summary Assign SKU to facility
// @Description Assign a SKU to a facility with threshold
// @Tags Facility SKU
// @Accept json
// @Produce json
// @Param facility_id path string true "Facility ID"
// @Param request body AssignSKURequest true "Assignment data"
// @Success 201 {object} helper.Response{data=FacilitySKUResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{facility_id}/skus [post]
func (h *FacilitySKUHandler) AssignSKU(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	facilityID, err := uuid.Parse(c.Params("facility_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	var req AssignSKURequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	result, err := h.service.AssignSKU(c.Context(), facilityID, companyID, &req)
	if err != nil {
		// Check if it's a validation error
		if err.Error() == "high_stock_threshold must be greater than or equal to low_stock_threshold" {
			return helper.SendBadRequest(c, err.Error())
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "SKU assigned successfully", result)
}

// ListByFacility godoc
// @Summary List SKUs assigned to facility
// @Description Get all SKUs assigned to a facility, optionally filtered by search term
// @Tags Facility SKU
// @Produce json
// @Param facility_id path string true "Facility ID"
// @Param search query string false "Search by SKU name, SKU code, or description"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListFacilitySKUResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{facility_id}/skus [get]
func (h *FacilitySKUHandler) ListByFacility(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	facilityID, err := uuid.Parse(c.Params("facility_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	var req ListFacilitySKURequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	result, err := h.service.ListByFacility(c.Context(), facilityID, companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "SKUs retrieved successfully", result)
}

// UpdateThreshold godoc
// @Summary Update SKU threshold in facility
// @Description Update low stock threshold for a SKU in facility
// @Tags Facility SKU
// @Accept json
// @Produce json
// @Param facility_id path string true "Facility ID"
// @Param sku_id path string true "SKU ID"
// @Param request body UpdateThresholdRequest true "Threshold data"
// @Success 200 {object} helper.Response{data=FacilitySKUResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{facility_id}/skus/{sku_id} [put]
func (h *FacilitySKUHandler) UpdateThreshold(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	facilityID, err := uuid.Parse(c.Params("facility_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	skuID, err := uuid.Parse(c.Params("sku_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid SKU ID")
	}

	var req UpdateThresholdRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	result, err := h.service.UpdateThreshold(c.Context(), facilityID, skuID, companyID, &req)
	if err != nil {
		if err.Error() == "SKU assignment not found" {
			return helper.SendNotFound(c, "SKU assignment not found")
		}
		// Check if it's a validation error
		if err.Error() == "high_stock_threshold must be greater than or equal to low_stock_threshold" {
			return helper.SendBadRequest(c, err.Error())
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Threshold updated successfully", result)
}

// UnassignSKU godoc
// @Summary Unassign SKU from facility
// @Description Remove SKU assignment from facility
// @Tags Facility SKU
// @Produce json
// @Param facility_id path string true "Facility ID"
// @Param sku_id path string true "SKU ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{facility_id}/skus/{sku_id} [delete]
func (h *FacilitySKUHandler) UnassignSKU(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	facilityID, err := uuid.Parse(c.Params("facility_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	skuID, err := uuid.Parse(c.Params("sku_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid SKU ID")
	}

	err = h.service.UnassignSKU(c.Context(), facilityID, skuID, companyID)
	if err != nil {
		if err.Error() == "SKU assignment not found" {
			return helper.SendNotFound(c, "SKU assignment not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "SKU unassigned successfully", nil)
}
