package role

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/pkg/helper"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RoleHandler struct {
	service IService
	cfg     config.App
}

func NewRoleHandler() IHandler {
	return &RoleHandler{
		NewRoleService(),
		config.GetApp(),
	}
}

// Index godoc
// @Summary List all roles (Reference only)
// @Description Get a paginated list of all roles from all companies. This endpoint is public and read-only (for reference only, no create/update/delete operations allowed).
// @Tags Role
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page" default(10)
// @Param search_value query string false "Search value"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/roles [get]
func (h *RoleHandler) Index(ctx *fiber.Ctx) error {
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
// @Summary Create a new role
// @Description Create a new role
// @Tags Role
// @Accept json
// @Produce json
// @Param request body RoleRequest true "Role data"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/roles [post]
func (h *RoleHandler) Store(ctx *fiber.Ctx) error {
	// validate request
	request := &RoleRequest{}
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
// @Summary Get role by ID (Reference only)
// @Description Get details of a specific role. This endpoint is public and read-only (for reference only).
// @Tags Role
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/roles/{id} [get]
func (h *RoleHandler) Show(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}

	role, err := h.service.Show(id)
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
		Data:    role,
	})
}

// Update godoc
// @Summary Update a role
// @Description Update an existing role
// @Tags Role
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param request body RoleRequest true "Updated role data"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/roles/{id} [put]
func (h *RoleHandler) Update(ctx *fiber.Ctx) error {
	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}

	request := &RoleRequest{}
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
// @Summary Delete a role
// @Description Delete a role by ID
// @Tags Role
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/roles/{id} [delete]
func (h *RoleHandler) Delete(ctx *fiber.Ctx) error {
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
		Message: "success delete role",
	})
}
