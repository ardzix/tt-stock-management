package superadmin

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/features/stock"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type SuperadminHandler struct {
	service      SuperadminService
	stockService stock.StockService
	validate     *validator.Validate
}

func NewSuperadminHandler(service SuperadminService, stockService stock.StockService) *SuperadminHandler {
	return &SuperadminHandler{
		service:      service,
		stockService: stockService,
		validate:     validator.New(),
	}
}

// ListStockAdjustments godoc
// @Summary List stock adjustments (Superadmin)
// @Description Show adjustment transactions (ADJUST_IN/ADJUST_OUT), optionally filtered by company, facility_sku, or facility. Includes before/after stock if present in notes
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by Company ID" format(uuid)
// @Param facility_id query string false "Filter by Facility ID" format(uuid)
// @Param facility_sku_id query string false "Filter by Facility SKU ID" format(uuid)
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=stock.ListStockAdjustmentResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/stock/adjustments [get]
func (h *SuperadminHandler) ListStockAdjustments(c *fiber.Ctx) error {
	var req stock.ListStockAdjustmentRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	if err := h.validate.Struct(&req); err != nil {
		return helper.SendBadRequest(c, helper.FormatValidationError(err))
	}

	// For superadmin, determine companyID filter:
	// 1. If company_id query provided, use it
	// 2. If facility_sku_id provided, resolve company_id from it (overrides query for safety)
	// 3. Otherwise, companyID will be uuid.Nil (global search)
	var companyID uuid.UUID

	// Option 1: company_id from query
	if req.CompanyID != "" {
		parsed, err := uuid.Parse(req.CompanyID)
		if err != nil {
			return helper.SendBadRequest(c, "Invalid company_id")
		}
		companyID = parsed
	}

	// Option 2: override with company resolved from facility_sku_id (if provided)
	if req.FacilitySKUID != "" {
		db := config.GetDBConnection()
		var companyIDStr string
		if err := db.Raw("SELECT company_id FROM facility_skus WHERE id = ? AND deleted_at IS NULL", req.FacilitySKUID).Scan(&companyIDStr).Error; err != nil {
			return helper.SendInternalServerError(c, fmt.Sprintf("Failed to resolve facility_sku: %v", err))
		}
		if companyIDStr == "" {
			return helper.SendBadRequest(c, "facility_sku not found")
		}
		parsed, err := uuid.Parse(companyIDStr)
		if err != nil {
			return helper.SendInternalServerError(c, fmt.Sprintf("Failed to parse company_id: %v", err))
		}
		companyID = parsed
	}

	result, err := h.stockService.ListAdjustments(c.Context(), companyID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "facility_sku") || strings.Contains(err.Error(), "invalid facility_sku_id") {
			return helper.SendBadRequest(c, err.Error())
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Adjustments retrieved successfully", result)
}

// User management handlers

// ListUsers godoc
// @Summary List all users (Superadmin only)
// @Description Get a paginated list of all users in the system
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param search query string false "Search by email, first name, or last name"
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListUsersResponse}
// @Failure 401 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users [get]
func (h *SuperadminHandler) ListUsers(c *fiber.Ctx) error {
	var req ListUsersRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	// Validate company_id if provided
	if req.CompanyID != "" {
		if _, err := uuid.Parse(req.CompanyID); err != nil {
			return helper.SendBadRequest(c, "Invalid company_id format")
		}
	}

	result, err := h.service.ListUsers(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Users retrieved successfully", result)
}

// GetUser godoc
// @Summary Get user by ID (Superadmin only)
// @Description Get detailed information about a specific user
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} helper.Response{data=UserDetailResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users/{id} [get]
func (h *SuperadminHandler) GetUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid user ID")
	}

	result, err := h.service.GetUser(c.Context(), id)
	if err != nil {
		return helper.SendNotFound(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "User retrieved successfully", result)
}

// CreateUser godoc
// @Summary Create a new user (Superadmin only)
// @Description Create a new user in the system
// @Tags Superadmin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserRequest true "User data"
// @Success 201 {object} helper.Response{data=UserDetailResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users [post]
func (h *SuperadminHandler) CreateUser(c *fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	// Custom validation: company_id required if IsSuperadmin=false, must be empty if IsSuperadmin=true
	if req.IsSuperadmin {
		if req.CompanyID != "" {
			return helper.SendBadRequest(c, "company_id must be empty when is_superadmin is true")
		}
	} else {
		if req.CompanyID == "" {
			return helper.SendBadRequest(c, "company_id is required when is_superadmin is false")
		}
		// Validate UUID format
		if _, err := uuid.Parse(req.CompanyID); err != nil {
			return helper.SendBadRequest(c, "invalid company_id format")
		}
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	result, err := h.service.CreateUser(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "User created successfully", result)
}

// UpdateUser godoc
// @Summary Update a user (Superadmin only)
// @Description Update an existing user
// @Tags Superadmin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param request body UpdateUserRequest true "Updated user data"
// @Success 200 {object} helper.Response{data=UserDetailResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users/{id} [put]
func (h *SuperadminHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid user ID")
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	// Custom validation: company_id required if IsSuperadmin=false, must be empty if IsSuperadmin=true
	if req.IsSuperadmin {
		if req.CompanyID != "" {
			return helper.SendBadRequest(c, "company_id must be empty when is_superadmin is true")
		}
	} else {
		if req.CompanyID == "" {
			return helper.SendBadRequest(c, "company_id is required when is_superadmin is false")
		}
		// Validate UUID format
		if _, err := uuid.Parse(req.CompanyID); err != nil {
			return helper.SendBadRequest(c, "invalid company_id format")
		}
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	result, err := h.service.UpdateUser(c.Context(), id, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "User updated successfully", result)
}

// DeleteUser godoc
// @Summary Delete a user (Superadmin only)
// @Description Delete a user from the system
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users/{id} [delete]
func (h *SuperadminHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid user ID")
	}

	// Prevent superadmin from deleting their own account
	currentUser, ok := c.Locals("user").(model.User)
	if ok && currentUser.ID == id {
		return helper.SendBadRequest(c, "You cannot delete your own user account")
	}

	if err := h.service.DeleteUser(c.Context(), id); err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "User deleted successfully", nil)
}

// Company management handlers

// ListCompanies godoc
// @Summary List all companies (Superadmin only)
// @Description Get a paginated list of all companies in the system
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param search query string false "Search by company name or PIC name"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} helper.Response{data=ListCompaniesResponse}
// @Failure 401 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/companies [get]
func (h *SuperadminHandler) ListCompanies(c *fiber.Ctx) error {
	var req ListCompaniesRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListCompanies(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Companies retrieved successfully", result)
}

// GetCompany godoc
// @Summary Get company by ID (Superadmin only)
// @Description Get detailed information about a specific company
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param id path string true "Company ID"
// @Success 200 {object} helper.Response{data=CompanyDetailResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/companies/{id} [get]
func (h *SuperadminHandler) GetCompany(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid company ID")
	}

	result, err := h.service.GetCompany(c.Context(), id)
	if err != nil {
		return helper.SendNotFound(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Company retrieved successfully", result)
}

// CreateCompany godoc
// @Summary Create a new company (Superadmin only)
// @Description Create a new company in the system
// @Tags Superadmin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCompanyRequest true "Company data"
// @Success 201 {object} helper.Response{data=CompanyDetailResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/companies [post]
func (h *SuperadminHandler) CreateCompany(c *fiber.Ctx) error {
	var req CreateCompanyRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	result, err := h.service.CreateCompany(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusCreated, "Company created successfully", result)
}

// UpdateCompany godoc
// @Summary Update a company (Superadmin only)
// @Description Update an existing company
// @Tags Superadmin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Company ID"
// @Param request body UpdateCompanyRequest true "Updated company data"
// @Success 200 {object} helper.Response{data=CompanyDetailResponse}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/companies/{id} [put]
func (h *SuperadminHandler) UpdateCompany(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid company ID")
	}

	var req UpdateCompanyRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	result, err := h.service.UpdateCompany(c.Context(), id, &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Company updated successfully", result)
}

// DeleteCompany godoc
// @Summary Delete a company (Superadmin only)
// @Description Delete a company from the system
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param id path string true "Company ID"
// @Success 200 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/companies/{id} [delete]
func (h *SuperadminHandler) DeleteCompany(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid company ID")
	}

	if err := h.service.DeleteCompany(c.Context(), id); err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Company deleted successfully", nil)
}

// User-Company assignment handlers

// AssignUserToCompany godoc
// @Summary Assign user to company (Superadmin only)
// @Description Assign a user to a company with a specific role
// @Tags Superadmin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AssignUserRequest true "Assignment data"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/assign-user [post]
func (h *SuperadminHandler) AssignUserToCompany(c *fiber.Ctx) error {
	var req AssignUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		return helper.SendBadRequest(c, err.Error())
	}

	if err := h.service.AssignUserToCompany(c.Context(), &req); err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "User assigned to company successfully", nil)
}

// RemoveUserFromCompany godoc
// @Summary Remove user from company (Superadmin only)
// @Description Remove a user's access from a company
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "User ID"
// @Param company_id path string true "Company ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users/{user_id}/companies/{company_id} [delete]
func (h *SuperadminHandler) RemoveUserFromCompany(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid user ID")
	}

	companyID, err := uuid.Parse(c.Params("company_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid company ID")
	}

	if err := h.service.RemoveUserFromCompany(c.Context(), userID, companyID); err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "User removed from company successfully", nil)
}

// GetUserCompanies godoc
// @Summary Get user's companies (Superadmin only)
// @Description Get all companies that a user has access to
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "User ID"
// @Success 200 {object} helper.Response{data=UserCompaniesResponse}
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/users/{user_id}/companies [get]
func (h *SuperadminHandler) GetUserCompanies(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return helper.SendBadRequest(c, "Invalid user ID")
	}

	result, err := h.service.GetUserCompanies(c.Context(), userID)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "User companies retrieved successfully", result)
}

// GetDashboard godoc
// @Summary Get superadmin dashboard analytics (Superadmin only)
// @Description Get analytics data including total companies, total users, daily transactions per company, and aggregated transactions by company
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param date_from query string false "Start date (YYYY-MM-DD)" format(date)
// @Param date_to query string false "End date (YYYY-MM-DD)" format(date)
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Success 200 {object} helper.Response{data=DashboardResponse}
// @Failure 401 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/dashboard [get]
func (h *SuperadminHandler) GetDashboard(c *fiber.Ctx) error {
	var req DashboardRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.GetDashboard(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Dashboard data retrieved successfully", result)
}

// Data overview (superadmin read-only)

// ListFacilities godoc
// @Summary List all facilities (Superadmin only)
// @Description List facilities with optional filter by company and search
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Param search query string false "Search by name/code"
// @Param status query string false "Filter by status (active/inactive)"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} helper.Response{data=ListFacilitiesResponse}
// @Router /api/v1/superadmin/facilities [get]
func (h *SuperadminHandler) ListFacilities(c *fiber.Ctx) error {
	var req ListFacilitiesRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListFacilities(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facilities retrieved successfully", result)
}

// GetFacility godoc
// @Summary Get facility by ID (Superadmin only)
// @Description Get details of a specific facility
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param id path string true "Facility ID" format(uuid)
// @Success 200 {object} helper.Response{data=FacilityDetailResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/facilities/{id} [get]
func (h *SuperadminHandler) GetFacility(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid facility ID")
	}

	result, err := h.service.GetFacility(c.Context(), id)
	if err != nil {
		if err.Error() == "facility not found" {
			return helper.SendNotFound(c, "Facility not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facility retrieved successfully", result)
}

// ListFacilitySKUs godoc
// @Summary List facility SKUs (Superadmin only)
// @Description List facility SKUs with optional filters by company, facility, sku
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Param facility_id query string false "Filter by facility ID" format(uuid)
// @Param sku_id query string false "Filter by SKU ID" format(uuid)
// @Param search query string false "Search by description"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} helper.Response{data=ListFacilitySKUResponse}
// @Router /api/v1/superadmin/facility-skus [get]
func (h *SuperadminHandler) ListFacilitySKUs(c *fiber.Ctx) error {
	var req ListFacilitySKURequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListFacilitySKUs(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Facility SKUs retrieved successfully", result)
}

// ListTransactions godoc
// @Summary List stock transactions (Superadmin only)
// @Description List stock transactions with filters (company, facility, trx_type, date range)
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Param facility_id query string false "Filter by facility ID" format(uuid)
// @Param trx_type query string false "Filter by trx_type (IN, OUT, ADJUST_IN, ADJUST_OUT)"
// @Param date_from query string false "Start date (YYYY-MM-DD)" format(date)
// @Param date_to query string false "End date (YYYY-MM-DD)" format(date)
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} helper.Response{data=ListTransactionsResponse}
// @Router /api/v1/superadmin/transactions [get]
func (h *SuperadminHandler) ListTransactions(c *fiber.Ctx) error {
	var req ListTransactionsRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListTransactions(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Transactions retrieved successfully", result)
}

// GetTransactionByID godoc
// @Summary Get transaction by ID (Superadmin only)
// @Description Get details of a specific stock transaction
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transaction ID" format(uuid)
// @Success 200 {object} helper.Response{data=stock.StockTransactionResponse}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/superadmin/transactions/{id} [get]
func (h *SuperadminHandler) GetTransactionByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return helper.SendBadRequest(c, "Invalid transaction ID")
	}

	// For superadmin, pass uuid.Nil as companyID to bypass company filter
	result, err := h.stockService.GetTransactionByID(c.Context(), id, uuid.Nil)
	if err != nil {
		if err.Error() == "transaction not found" {
			return helper.SendNotFound(c, "Transaction not found")
		}
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Transaction retrieved successfully", result)
}

// ListStockOnHand godoc
// @Summary List stock on hand (Superadmin only)
// @Description List stock balances with filters (company, facility, sku, status)
// @Tags Superadmin
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Param facility_id query string false "Filter by facility ID" format(uuid)
// @Param sku_id query string false "Filter by SKU ID" format(uuid)
// @Param status query string false "Filter by status (optimal, low, out_of_stock, overstock), comma-separated for multiple"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} helper.Response{data=ListStockOnHandResponse}
// @Router /api/v1/superadmin/stock-on-hand [get]
func (h *SuperadminHandler) ListStockOnHand(c *fiber.Ctx) error {
	var req ListStockOnHandRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	result, err := h.service.ListStockOnHand(c.Context(), &req)
	if err != nil {
		return helper.SendInternalServerError(c, err.Error())
	}

	return helper.SendSuccess(c, fiber.StatusOK, "Stock on hand retrieved successfully", result)
}

// DownloadStockOnHand godoc
// @Summary Download stock on hand as Excel (Superadmin only)
// @Description Download stock on hand as Excel file with the same filters as list endpoint
// @Tags Superadmin
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID" format(uuid)
// @Param facility_id query string false "Filter by facility ID" format(uuid)
// @Param sku_id query string false "Filter by SKU ID" format(uuid)
// @Param status query string false "Filter by status (optimal, low, out_of_stock, overstock), comma-separated for multiple"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {file} application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Router /api/v1/superadmin/stock-on-hand/download [get]
func (h *SuperadminHandler) DownloadStockOnHand(c *fiber.Ctx) error {
	var req ListStockOnHandRequest
	if err := c.QueryParser(&req); err != nil {
		return helper.SendBadRequest(c, "Invalid query parameters")
	}

	// Set limit to a large number to get all data for export
	req.Limit = 10000
	req.Page = 1

	result, err := h.service.ListStockOnHand(c.Context(), &req)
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
	headers := []string{"Company", "Facility", "SKU Code", "SKU Name", "Category", "Unit", "On Hand Qty", "Min Stock", "Max Stock", "Status", "Last Movement", "Updated At"}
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
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item.Company.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item.Facility.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), item.SKU.SKUCode)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), item.SKU.SKUName)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), item.SKU.Category)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), item.SKU.Unit)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), item.OnHandQty)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), item.MinStock)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), item.MaxStock)
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), item.Status)
		if item.LastMovement != nil {
			f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), item.LastMovement.Format("2006-01-02 15:04:05"))
		}
		f.SetCellValue(sheetName, fmt.Sprintf("L%d", row), item.UpdatedAt.Format("2006-01-02 15:04:05"))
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
