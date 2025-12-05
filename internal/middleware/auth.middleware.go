package middleware

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func AuthMiddleware(ctx *fiber.Ctx) error {
	authHeader := ctx.Get("Authorization")
	if authHeader == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: "Authorization header is required",
		})
	}

	// Extract token from the header
	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: "Invalid authorization format",
		})
	}
	tokenString := tokenParts[1]

	db := config.GetDBConnection()

	session := model.Session{}
	if err := db.Where("token = ?", tokenString).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return unauthorized(ctx, "Invalid or expired session")
		}

		code := time.Now().UnixMilli()
		helper.Exception(err, code)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: fmt.Sprintf("Error while checking session, code: %d", code),
		})
	}

	if time.Now().After(session.ExpiresAt) {
		return unauthorized(ctx, "Session expired")
	}

	encryption := config.GetEncryption()
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return encryption.JwtSecretKey, nil
	})
	if err != nil || !token.Valid {
		return unauthorized(ctx, "Invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return unauthorized(ctx, "Invalid token claims")
	}

	userIDClaim, ok := claims["user_id"].(string)
	if !ok {
		return unauthorized(ctx, "Invalid token: missing user id")
	}

	if userIDClaim != session.UserID.String() {
		return unauthorized(ctx, "Session does not belong to the token owner")
	}

	user := model.User{}
	if err := db.Where("id = ?", session.UserID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return unauthorized(ctx, "Unauthorized")
		}

		helper.Exception(err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to load user",
		})
	}

	// Set user in context
	ctx.Locals("user", user)
	ctx.Locals("session", session)

	// Set company_id from session (this is the active company for this session)
	if session.CompanyID != (uuid.UUID{}) {
		ctx.Locals("company_id", session.CompanyID)
	} else {
		// Log warning if company_id is empty - user might need to switch company
		fmt.Printf("WARNING: Session %s has empty CompanyID. User might need to switch company.\n", session.ID)
	}

	return ctx.Next()
}

func LimitReachedMiddleware(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
		Code:    fiber.StatusBadRequest,
		Success: false,
		Message: "Oops! You've made too many failed login attempts. Please wait 5 minutes before trying again or click Forgot Password to reset it.",
	})
}
func unauthorized(ctx *fiber.Ctx, message string) error {
	return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
		Code:    fiber.StatusUnauthorized,
		Success: false,
		Message: message,
	})
}

// SuperadminMiddleware checks if the user is a superadmin
// This middleware must be called after AuthMiddleware
func SuperadminMiddleware(ctx *fiber.Ctx) error {
	user, ok := ctx.Locals("user").(model.User)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: "Unauthorized: user not found in context",
		})
	}

	if !user.IsSuperadmin {
		return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
			Code:    fiber.StatusForbidden,
			Success: false,
			Message: "Forbidden: superadmin access required",
		})
	}

	return ctx.Next()
}

// CompanyRoleMiddleware checks if the user has proper role in the company
// This middleware must be called after AuthMiddleware
// Blocks superadmin from accessing company endpoints
// Allows Admin (full access) and Management (read-only)
func CompanyRoleMiddleware(ctx *fiber.Ctx) error {
	user, ok := ctx.Locals("user").(model.User)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(helper.Response{
			Code:    fiber.StatusUnauthorized,
			Success: false,
			Message: "Unauthorized: user not found in context",
		})
	}

	// Block superadmin from accessing company endpoints
	if user.IsSuperadmin {
		return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
			Code:    fiber.StatusForbidden,
			Success: false,
			Message: "Forbidden: superadmin cannot access company endpoints",
		})
	}

	// Get company_id from context (set by AuthMiddleware)
	companyID, ok := ctx.Locals("company_id").(uuid.UUID)
	if !ok || companyID == (uuid.UUID{}) {
		return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
			Code:    fiber.StatusForbidden,
			Success: false,
			Message: "Forbidden: no active company",
		})
	}

	// Get user's role in this company
	db := config.GetDBConnection()
	var userCompany model.UserCompany
	err := db.Where("user_id = ? AND company_id = ?", user.ID, companyID).
		Preload("Role").
		First(&userCompany).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
				Code:    fiber.StatusForbidden,
				Success: false,
				Message: "Forbidden: you don't have access to this company",
			})
		}
		helper.Exception(err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to check user role",
		})
	}

	// Check role and HTTP method
	if userCompany.Role == nil {
		return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
			Code:    fiber.StatusForbidden,
			Success: false,
			Message: "Forbidden: invalid role",
		})
	}

	roleName := strings.ToLower(userCompany.Role.Name)
	method := ctx.Method()

	// Management role: only allow GET requests
	if roleName == "management" {
		if method != "GET" {
			return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
				Code:    fiber.StatusForbidden,
				Success: false,
				Message: "Forbidden: Management role can only read data",
			})
		}
	}

	// Admin role: allow all methods (GET, POST, PUT, DELETE)
	if roleName != "admin" && roleName != "management" {
		return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
			Code:    fiber.StatusForbidden,
			Success: false,
			Message: "Forbidden: invalid role",
		})
	}

	// Set role in context for potential use in handlers
	ctx.Locals("user_role", roleName)
	ctx.Locals("user_company", userCompany)

	return ctx.Next()
}
