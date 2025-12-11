package user

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/pkg/helper"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	service IService
	cfg     config.App
}

func NewUserHandler() IHandler {
	return &UserHandler{
		NewUserService(),
		config.GetApp(),
	}
}

// Index godoc
// @Summary List users in company
// @Description Get a paginated list of users that have access to the current company
// @Tags User
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page" default(10)
// @Param search_value query string false "Search value"
// @Param search_columns query string false "Search columns"
// @Param sort query string false "Sort column"
// @Param order query string false "Sort order (asc/desc)"
// @Success 200 {object} helper.Response{data=helper.IndexResponse}
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/users [get]
func (h *UserHandler) Index(ctx *fiber.Ctx) error {
	// Get company_id from context
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: err.Error(),
		})
	}

	request := &helper.PaginationRequest{}
	if err := ctx.QueryParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	results, err := h.service.Index(request, companyID)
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
// @Summary Create user in company
// @Description Create a new user and assign them to the current company with the specified role. If user already exists, they will be added to the company.
// @Tags User
// @Accept json
// @Produce json
// @Param request body CreateUserRequest true "User data" example({"email":"user@example.com","password":"SecurePassword123!","first_name":"John","last_name":"Doe","role_id":"a1840e81-e458-49cb-b702-af0b109b61c5"})
// @Success 201 {object} helper.Response{data=UserResponse}
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/users [post]
func (h *UserHandler) Store(ctx *fiber.Ctx) error {
	// Get company_id from context
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: err.Error(),
		})
	}

	// validate request
	request := &CreateUserRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		errorBag := helper.ValidateStore(request)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
			Error:   errorBag,
		})
	}

	results, err := h.service.Store(request, companyID)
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

	return ctx.Status(fiber.StatusCreated).JSON(helper.Response{
		Code:    fiber.StatusCreated,
		Success: true,
		Message: "User created successfully",
		Data:    results,
	})
}

// Show godoc
// @Summary Get user by ID
// @Description Get user details by ID (must have access to current company)
// @Tags User
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} helper.Response{data=UserResponse}
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) Show(ctx *fiber.Ctx) error {
	// Get company_id from context
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: err.Error(),
		})
	}

	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}

	user, err := h.service.Show(id, companyID)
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
		Data:    user,
	})
}

// Update godoc
// @Summary Update user
// @Description Update user information and/or role in the current company
// @Tags User
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body UpdateUserRequest true "Updated user data" example({"email":"user@example.com","first_name":"John","last_name":"Doe","role_id":"a1840e81-e458-49cb-b702-af0b109b61c5"})
// @Success 200 {object} helper.Response{data=UserResponse}
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) Update(ctx *fiber.Ctx) error {
	// Get company_id from context
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: err.Error(),
		})
	}

	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}

	request := &UpdateUserRequest{}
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

	results, err := h.service.Update(id, request, companyID)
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
// @Summary Remove user from company
// @Description Remove user access from the current company (does not delete the user account)
// @Tags User
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) Delete(ctx *fiber.Ctx) error {
	// Get company_id from context
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: err.Error(),
		})
	}

	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "invalid id format",
		})
	}
	if err := h.service.Delete(id, companyID); err != nil {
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
		Message: "User removed from company successfully",
	})
}
