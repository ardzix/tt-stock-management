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
