package auth

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	service       IService
	encryptionCfg config.Encryption
}

func NewAuthHandler() IHandler {
	return &AuthHandler{
		NewAuthService(),
		config.GetEncryption(),
	}
}

func (h *AuthHandler) Register(ctx *fiber.Ctx) error {
	// validate request
	request := &RegisterRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		errorBag := helper.ValidateStore(request)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
			Error:   errorBag,
		})
	}

	results, err := h.service.Register(request)
	if err != nil {

		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: true,
			Message: err.Error(),
			Data:    results,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Success",
		Data:    results,
	})
}

func (h *AuthHandler) RefreshToken(ctx *fiber.Ctx) error {
	request := &RefreshTokenRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		errorBag := helper.ValidateStore(request)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
			Error:   errorBag,
		})
	}

	localCtx := context.WithValue(ctx.Context(), "user_agent", ctx.Get("User-Agent"))
	results, err := h.service.RefreshToken(localCtx, request)
	if err != nil {

		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: true,
			Message: err.Error(),
			Data:    results,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Success",
		Data:    results,
	})
}

func (h *AuthHandler) Login(ctx *fiber.Ctx) error {
	encrypted := EncryptedRequest{}
	if err := ctx.BodyParser(&encrypted); err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "payload (encrypted) are required",
		})
	}

	payloadJson, err := helper.DecryptAES(encrypted.Payload, h.encryptionCfg.ExternalDecryptionKey)
	if err != nil {
		helper.Exception(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "failed decrypt payload",
		})
	}

	request, err := ValidateLogin(payloadJson)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	localCtx := context.WithValue(ctx.Context(), "user_agent", ctx.Get("User-Agent"))
	result, err := h.service.Login(localCtx, request)
	if err != nil {
		errorMessage := err.Error()
		if errorMessage == "invalid email or password" {
			errorMessage = "Invalid credentials. Please try again."
		}

		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: errorMessage,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "login success",
		Data:    result,
	})
}

func (h *AuthHandler) GetSession(ctx *fiber.Ctx) error {
	user, ok := ctx.Locals("user").(model.User)
	if !ok {
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to retrieve user from context",
		})
	}

	result, err := h.service.GetSession(user.ID)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "session result",
		Data:    result,
	})
}

func (h *AuthHandler) UpdatePassword(ctx *fiber.Ctx) error {
	user, ok := ctx.Locals("user").(model.User)
	if !ok {
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to retrieve user from context",
		})
	}
	// validate request
	request := &UpdatePasswordRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		errorBag := helper.ValidateStore(request)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
			Error:   errorBag,
		})
	}

	err := h.service.UpdatePassword(user.ID, request)
	if err != nil {

		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: true,
			Message: err.Error(),
			Data:    nil,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Success",
		Data:    nil,
	})
}
