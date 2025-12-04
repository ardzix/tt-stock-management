package dashboard

import (
	"StockManagementServer/pkg/helper"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DashboardHandler struct {
	service DashboardService
}

func NewDashboardHandler(service DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

// GetOverview godoc
// @Summary Get dashboard overview
// @Description Get overview statistics for the dashboard. Optionally filter by facility using query parameter.
// @Tags Dashboard
// @Produce json
// @Param facility_id query string false "Facility ID to filter metrics by specific facility"
// @Success 200 {object} helper.Response{data=DashboardOverviewResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/overview [get]
func (h *DashboardHandler) GetOverview(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	facilityIDParam := c.Query("facility_id", "")

	var result *DashboardOverviewResponse
	if facilityIDParam != "" {
		facilityID, err := uuid.Parse(facilityIDParam)
		if err != nil {
			return helper.SendBadRequest(c, "Invalid facility_id")
		}
		result, err = h.service.GetOverviewByFacility(c.Context(), companyID, facilityID)
	} else {
		result, err = h.service.GetOverview(c.Context(), companyID)
	}

	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Overview retrieved successfully", result)
}

// GetStockMovement godoc
// @Summary Get stock movement chart data
// @Description Get daily stock movement for the last N days
// @Tags Dashboard
// @Produce json
// @Param days query int false "Number of days" default(7)
// @Success 200 {object} helper.Response{data=[]StockMovementResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/stock-movement [get]
func (h *DashboardHandler) GetStockMovement(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	days, _ := strconv.Atoi(c.Query("days", "7"))

	result, err := h.service.GetStockMovement(c.Context(), companyID, days)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Stock movement retrieved successfully", result)
}

// GetTopInboundProducts godoc
// @Summary Get top inbound products
// @Description Get top products by inbound quantity
// @Tags Dashboard
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} helper.Response{data=[]TopProductResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/top-inbound [get]
func (h *DashboardHandler) GetTopInboundProducts(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.service.GetTopInboundProducts(c.Context(), companyID, limit)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Top inbound products retrieved successfully", result)
}

// GetTopOutboundProducts godoc
// @Summary Get top outbound products
// @Description Get top products by outbound quantity
// @Tags Dashboard
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} helper.Response{data=[]TopProductResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/top-outbound [get]
func (h *DashboardHandler) GetTopOutboundProducts(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.service.GetTopOutboundProducts(c.Context(), companyID, limit)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Top outbound products retrieved successfully", result)
}

// GetFacilityStock godoc
// @Summary Get facility stock summary
// @Description Get stock summary per facility
// @Tags Dashboard
// @Produce json
// @Success 200 {object} helper.Response{data=[]FacilityStockResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/facility-stock [get]
func (h *DashboardHandler) GetFacilityStock(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	result, err := h.service.GetFacilityStock(c.Context(), companyID)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facility stock summary retrieved successfully", result)
}

// GetStockDistribution godoc
// @Summary Get stock distribution per warehouse
// @Description Get stock distribution across all warehouses with percentages
// @Tags Dashboard
// @Produce json
// @Success 200 {object} helper.Response{data=StockDistributionResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/stock-distribution [get]
func (h *DashboardHandler) GetStockDistribution(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	result, err := h.service.GetStockDistribution(c.Context(), companyID)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Stock distribution retrieved successfully", result)
}

// GetTopMovingSKUs godoc
// @Summary Get top moving SKUs
// @Description Get top moving SKUs based on transaction activity over specified period
// @Tags Dashboard
// @Produce json
// @Param days query int false "Number of days" default(30)
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} helper.Response{data=[]TopMovingSKUResponse}
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/dashboard/top-moving-skus [get]
func (h *DashboardHandler) GetTopMovingSKUs(c *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(c)
	if err != nil {
		return helper.SendUnauthorized(c, "Unauthorized")
	}

	days, _ := strconv.Atoi(c.Query("days", "30"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.service.GetTopMovingSKUs(c.Context(), companyID, days, limit)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Top moving SKUs retrieved successfully", result)
}
