package vehicle

import (
	"StockManagementServer/pkg/helper"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type VehicleHandler struct {
	service  VehicleService
	validate *validator.Validate
}

func NewVehicleHandler(service VehicleService) *VehicleHandler {
	return &VehicleHandler{
		service:  service,
		validate: validator.New(),
	}
}

// CreateVehicle godoc
// @Summary Create a new vehicle
// @Description Register a new vehicle to a facility
// @Tags Vehicle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateVehicleRequest true "Vehicle data"
// @Success 201 {object} helper.Response{data=VehicleResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/vehicles [post]
func (h *VehicleHandler) CreateVehicle(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	userID, err := helper.GetUserIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	var req CreateVehicleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	result, err := h.service.Create(c.Context(), companyID, userID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "Vehicle created successfully", result)
}

// GetVehicle godoc
// @Summary Get vehicle by ID
// @Description Get details of a specific vehicle
// @Tags Vehicle
// @Produce json
// @Security BearerAuth
// @Param id path string true "Vehicle ID"
// @Success 200 {object} helper.Response{data=VehicleResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/vehicles/{id} [get]
func (h *VehicleHandler) GetVehicle(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid vehicle ID")
	}

	result, err := h.service.GetByID(c.Context(), id, companyID)
	if err != nil {
		return helper.SendNotFound(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Vehicle retrieved successfully", result)
}

// ListVehicles godoc
// @Summary List all vehicles
// @Description Get a paginated list of vehicles
// @Tags Vehicle
// @Produce json
// @Security BearerAuth
// @Param facility_id query string false "Filter by facility"
// @Param type query string false "Filter by type (Truck/Van/Pickup)"
// @Param status query string false "Filter by status"
// @Param search query string false "Search by vehicle_id or license_plate"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListVehicleResponse}
// @Failure 500 {object} helper.Response
// @Router /api/v1/vehicles [get]
func (h *VehicleHandler) ListVehicles(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	var req ListVehicleRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.List(c.Context(), &req, companyID)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Vehicles retrieved successfully", result)
}

// ListVehiclesByFacility godoc
// @Summary List vehicles by facility
// @Description Get all vehicles registered to a specific facility
// @Tags Vehicle
// @Produce json
// @Security BearerAuth
// @Param facility_id path string true "Facility ID"
// @Success 200 {object} helper.Response{data=[]VehicleResponse}
// @Failure 500 {object} helper.Response
// @Router /api/v1/facilities/{facility_id}/vehicles [get]
func (h *VehicleHandler) ListVehiclesByFacility(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	facilityID, err := uuid.Parse(c.Params("facility_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	result, err := h.service.ListByFacility(c.Context(), facilityID, companyID)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Vehicles retrieved successfully", result)
}

// UpdateVehicle godoc
// @Summary Update a vehicle
// @Description Update an existing vehicle
// @Tags Vehicle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Vehicle ID"
// @Param request body UpdateVehicleRequest true "Updated vehicle data"
// @Success 200 {object} helper.Response{data=VehicleResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/vehicles/{id} [put]
func (h *VehicleHandler) UpdateVehicle(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid vehicle ID")
	}

	var req UpdateVehicleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	result, err := h.service.Update(c.Context(), id, companyID, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Vehicle updated successfully", result)
}

// DeleteVehicle godoc
// @Summary Delete a vehicle
// @Description Delete a vehicle by ID
// @Tags Vehicle
// @Produce json
// @Security BearerAuth
// @Param id path string true "Vehicle ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/vehicles/{id} [delete]
func (h *VehicleHandler) DeleteVehicle(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, err.Error())
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid vehicle ID")
	}

	if err := h.service.Delete(c.Context(), id, companyID); err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Vehicle deleted successfully", nil)
}

