package auth

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"encoding/json"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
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

// Register godoc
// @Summary Register a new user
// @Description Register a new user account. If company data is provided, a new company will be created and the user will be assigned as Admin. If no company data is provided, the user will be created without a company and must be invited to join a company.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data (company is optional)"
// @Success 200 {object} helper.Response{data=RegisterResponse}
// @Failure 400 {object} helper.Response
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(ctx *fiber.Ctx) error {
	// Parse body as map first to handle UUID parsing errors gracefully
	var bodyMap map[string]interface{}
	if err := json.Unmarshal(ctx.Body(), &bodyMap); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Invalid JSON format",
		})
	}

	// Build request struct with proper UUID parsing
	request := &RegisterRequest{}

	// Parse string fields
	if email, ok := bodyMap["email"].(string); ok {
		request.Email = email
	}
	if password, ok := bodyMap["password"].(string); ok {
		request.Password = password
	}
	if firstName, ok := bodyMap["first_name"].(string); ok {
		request.FirstName = firstName
	}
	if lastName, ok := bodyMap["last_name"].(string); ok {
		request.LastName = lastName
	}

	if companyRaw, ok := bodyMap["company"]; ok {
		if companyMap, ok := companyRaw.(map[string]interface{}); ok && len(companyMap) > 0 {
			companyRequest := &RegisterCompanyRequest{}
			if name, ok := companyMap["name"].(string); ok {
				companyRequest.Name = name
			}
			request.CompanyData = companyRequest
		}
	}

	// Validate request
	validator := validator.New()
	if err := validator.Struct(request); err != nil {
		errorBag := helper.GetErrorValidation(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: helper.FormatValidationError(err),
			Error:   errorBag,
		})
	}

	// Validate company name if company data is provided
	manualErrors := make(map[string][]string)
	if request.CompanyData != nil {
		companyName := strings.TrimSpace(request.CompanyData.Name)
		request.CompanyData.Name = companyName
		if companyName == "" {
			manualErrors["company.name"] = append(manualErrors["company.name"], "company name is required")
		}
	}

	if len(manualErrors) > 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Validation failed",
			Error:   manualErrors,
		})
	}

	results, err := h.service.Register(request)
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
		Message: "Success",
		Data:    results,
	})
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh token data"
// @Success 200 {object} helper.Response{data=RefreshTokenResponse}
// @Failure 400 {object} helper.Response
// @Router /api/v1/auth/refresh-token [post]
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

// Login godoc
// @Summary Login user
// @Description Login with email and password. Data is protected by HTTPS/TLS encryption in transit.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} helper.Response{data=LoginResponse}
// @Failure 400 {object} helper.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(ctx *fiber.Ctx) error {
	request := &LoginRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		errorBag := helper.ValidateStore(request)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
			Error:   errorBag,
		})
	}

	validator := validator.New()
	if err := validator.Struct(request); err != nil {
		errorBag := helper.GetErrorValidation(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: helper.FormatValidationError(err),
			Error:   errorBag,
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

// GetSession godoc
// @Summary Get current session
// @Description Get current user session information
// @Tags Auth
// @Produce json
// @Success 200 {object} helper.Response{data=SessionResponse}
// @Failure 400 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/auth/session [get]
func (h *AuthHandler) GetSession(ctx *fiber.Ctx) error {
	user, ok := ctx.Locals("user").(model.User)
	if !ok {
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to retrieve user from context",
		})
	}

	// Get company_id from context (set by AuthMiddleware)
	companyID := uuid.Nil
	if companyIDVal, ok := ctx.Locals("company_id").(uuid.UUID); ok {
		companyID = companyIDVal
	}

	result, err := h.service.GetSession(user.ID, companyID)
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

// UpdatePassword godoc
// @Summary Update user password
// @Description Update current user password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body UpdatePasswordRequest true "Password update data"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Security BearerAuth
// @Router /api/v1/auth/password [put]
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
