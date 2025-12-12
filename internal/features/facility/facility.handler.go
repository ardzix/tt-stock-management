package facility

import (
	"StockManagementServer/pkg/helper"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type FacilityHandler struct {
	service  FacilityService
	validate *validator.Validate
}

func NewFacilityHandler(service FacilityService) *FacilityHandler {
	return &FacilityHandler{
		service:  service,
		validate: validator.New(),
	}
}

// Create godoc
// @Summary Create a new facility
// @Description Create a new warehouse/facility
// @Tags Facility
// @Accept json
// @Produce json
// @Param request body CreateFacilityRequest true "Facility data"
// @Success 201 {object} helper.Response{data=FacilityResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities [post]
func (h *FacilityHandler) Create(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	var req CreateFacilityRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	result, err := h.service.Create(c.Context(), companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "Facility created successfully", result)
}

// GetByID godoc
// @Summary Get facility by ID
// @Description Get details of a specific facility
// @Tags Facility
// @Produce json
// @Param id path string true "Facility ID"
// @Success 200 {object} helper.Response{data=FacilityResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{id} [get]
func (h *FacilityHandler) GetByID(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	result, err := h.service.GetByID(c.Context(), id, companyID)
	if err != nil {
		if err.Error() == "facility not found" {
			return helper.SendNotFound(c, "Facility not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facility retrieved successfully", result)
}

// List godoc
// @Summary List all facilities
// @Description Get a paginated list of facilities
// @Tags Facility
// @Produce json
// @Param search query string false "Search by code or name"
// @Param status query string false "Filter by status (active/inactive)"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListFacilityResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities [get]
func (h *FacilityHandler) List(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	var req ListFacilityRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.List(c.Context(), companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facilities retrieved successfully", result)
}

// Update godoc
// @Summary Update a facility
// @Description Update an existing facility
// @Tags Facility
// @Accept json
// @Produce json
// @Param id path string true "Facility ID"
// @Param request body UpdateFacilityRequest true "Updated facility data"
// @Success 200 {object} helper.Response{data=FacilityResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{id} [put]
func (h *FacilityHandler) Update(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	var req UpdateFacilityRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	result, err := h.service.Update(c.Context(), id, companyID, &req)
	if err != nil {
		if err.Error() == "facility not found" {
			return helper.SendNotFound(c, "Facility not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facility updated successfully", result)
}

// Delete godoc
// @Summary Delete a facility
// @Description Delete a facility (only if no stock exists)
// @Tags Facility
// @Produce json
// @Param id path string true "Facility ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/facilities/{id} [delete]
func (h *FacilityHandler) Delete(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	err = h.service.Delete(c.Context(), id, companyID)
	if err != nil {
		if err.Error() == "facility not found" {
			return helper.SendNotFound(c, "Facility not found")
		}
		if err.Error() == "cannot delete facility with existing stock" {
			return helper.SendBadRequest(c, "Cannot delete facility with existing stock")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facility deleted successfully", nil)
}
