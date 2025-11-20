package user_company

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserCompanyHandler struct {
	service *UserCompanyService
}

func NewUserCompanyHandler() *UserCompanyHandler {
	return &UserCompanyHandler{
		service: NewUserCompanyService(),
	}
}

// GetMyCompanies godoc
// @Summary Get user's companies
// @Description Get all companies that the authenticated user has access to
// @Tags User Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} helper.Response{data=UserCompaniesResponse}
// @Failure 401 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/user/companies [get]
func (h *UserCompanyHandler) GetMyCompanies(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(model.User)

	companies, err := h.service.GetUserCompanies(ctx.Context(), user.ID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to get companies",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Companies retrieved successfully",
		Data:    companies,
	})
}

// SwitchCompany godoc
// @Summary Switch active company
// @Description Switch the active company for the current user session
// @Tags User Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwitchCompanyRequest true "Company ID to switch to"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/user/companies/switch [post]
func (h *UserCompanyHandler) SwitchCompany(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(model.User)

	var req SwitchCompanyRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Invalid request body",
		})
	}

	validate := validator.New()
	if err := validate.Struct(&req); err != nil {
		errorBag := helper.GetErrorValidation(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: helper.FormatValidationError(err),
			Error:   errorBag,
		})
	}

	companyID, err := uuid.Parse(req.CompanyID)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Invalid company ID format",
		})
	}

	if err := h.service.SwitchCompany(ctx.Context(), user.ID, companyID); err != nil {
		if err.Error() == "you don't have access to this company" {
			return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
				Code:    fiber.StatusForbidden,
				Success: false,
				Message: err.Error(),
			})
		}

		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to switch company",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Company switched successfully. Please login again to continue.",
	})
}

