package company

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/pkg/helper"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CompanyHandler struct {
	service IService
	cfg     config.App
}

func NewCompanyHandler() IHandler {
	return &CompanyHandler{
		NewCompanyService(),
		config.GetApp(),
	}
}

// Index godoc
// @Summary List all companies
// @Description Get a paginated list of companies. This endpoint is public and does not require authentication.
// @Tags Company
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page" default(10)
// @Param search_value query string false "Search value"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/companies [get]
func (h *CompanyHandler) Index(ctx *fiber.Ctx) error {
	request := &helper.PaginationRequest{}
	if err := ctx.QueryParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	results, err := h.service.Index(request)
	if err != nil {
		customError := &helper.CustomError{}
		if errors.As(err, &customError) {
			// Custom error detected
			return ctx.Status(customError.Code).JSON(helper.Response{
				Code:    customError.Code,
				Success: false,
				Message: customError.Message,
			})
		}

		// error (fallback)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Internal Server Error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Success",
		Data:    results,
	})
}

// Store godoc
// @Summary Create a new company
// @Description Create a new company
// @Tags Company
// @Accept json
// @Produce json
// @Param request body CreateCompanyRequest true "Company data"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/companies [post]
func (h *CompanyHandler) Store(ctx *fiber.Ctx) error {
	// validate request
	request := &CreateCompanyRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		errorBag := helper.ValidateStore(request)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
			Error:   errorBag,
		})
	}

	results, err := h.service.Store(request)
	if err != nil {
		customError := &helper.CustomError{}
		if errors.As(err, &customError) {
			// Custom error detected
			return ctx.Status(customError.Code).JSON(helper.Response{
				Code:    customError.Code,
				Success: false,
				Message: customError.Message,
			})
		}

		// error (fallback)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Internal Server Error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Success",
		Data:    results,
	})
}

// Show godoc
// @Summary Get company by ID
// @Description Get details of a specific company
// @Tags Company
// @Produce json
// @Param id path string true "Company ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/companies/{id} [get]
func (h *CompanyHandler) Show(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}

	device, err := h.service.Show(id)
	if err != nil {
		customError := &helper.CustomError{}
		if errors.As(err, &customError) {
			// Custom error detected
			return ctx.Status(customError.Code).JSON(helper.Response{
				Code:    customError.Code,
				Success: false,
				Message: customError.Message,
			})
		}

		// error (fallback)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Internal Server Error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "success",
		Data:    device,
	})
}

// Update godoc
// @Summary Update a company
// @Description Update an existing company
// @Tags Company
// @Accept json
// @Produce json
// @Param id path string true "Company ID"
// @Param request body UpdateCompanyRequest true "Updated company data"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/companies/{id} [put]
func (h *CompanyHandler) Update(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}

	request := &UpdateCompanyRequest{}
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	errorBag := helper.ValidateStore(request)
	if len(errorBag) > 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: fiber.ErrBadRequest.Message,
			Error:   errorBag,
		})
	}

	results, err := h.service.Update(id, request)
	if err != nil {
		customError := &helper.CustomError{}
		if errors.As(err, &customError) {
			// Custom error detected
			return ctx.Status(customError.Code).JSON(helper.Response{
				Code:    customError.Code,
				Success: false,
				Message: customError.Message,
			})
		}

		// error (fallback)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Internal Server Error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Success",
		Data:    results,
	})
}

// Delete godoc
// @Summary Delete a company
// @Description Delete a company by ID
// @Tags Company
// @Produce json
// @Param id path string true "Company ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/companies/{id} [delete]
func (h *CompanyHandler) Delete(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}
	if err := h.service.Delete(id); err != nil {
		customError := &helper.CustomError{}
		if errors.As(err, &customError) {
			// Custom error detected
			return ctx.Status(customError.Code).JSON(helper.Response{
				Code:    customError.Code,
				Success: false,
				Message: customError.Message,
			})
		}

		// error (fallback)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Internal Server Error",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "success delete user",
	})
}
