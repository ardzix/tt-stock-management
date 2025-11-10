package helper

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PaginationRequest struct {
	Page          int    `json:"page" form:"page" query:"page"`
	PageSize      int    `json:"page_size" form:"page_size" query:"page_size"`
	SearchColumns string `json:"search_columns" form:"search_columns" query:"search_columns"`
	SearchValue   string `json:"search_value" form:"search_value" query:"search_value"`
	FilterColumns string `json:"filter_columns" form:"filter_columns" query:"filter_columns"`
	FilterValue   string `json:"filter_value" form:"filter_value" query:"filter_value"`
	Sort          string `json:"sort" form:"sort" query:"sort"`
	Order         string `json:"order" form:"order" query:"order"`
}

func ValidateStore[T any](request T) map[string][]string {
	validator := validator.New()
	errorBag := make(map[string][]string)

	if err := validator.Struct(request); err != nil {
		errorBag = GetErrorValidation(err)
	}

	return errorBag
}

func Transport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 50,
		TLSHandshakeTimeout: 60 * time.Second,
	}
}

// GetUserFromFiberContext gets user from fiber context
func GetUserFromFiberContext(c *fiber.Ctx) (interface{}, error) {
	user := c.Locals("user")
	if user == nil {
		return nil, errors.New("user not found in context")
	}
	return user, nil
}

// GetCompanyIDFromContext extracts company_id from context
func GetCompanyIDFromContext(ctx context.Context) (uuid.UUID, error) {
	// Try to get from fiber context if available
	if fiberCtx, ok := ctx.Value("fiber_ctx").(*fiber.Ctx); ok {
		user := fiberCtx.Locals("user")
		if user == nil {
			return uuid.Nil, errors.New("user not found in context")
		}

		// Assuming user has CompanyID field - you might need to adjust this based on your User model
		type UserWithCompany interface {
			GetCompanyID() uuid.UUID
		}

		if userWithCompany, ok := user.(UserWithCompany); ok {
			return userWithCompany.GetCompanyID(), nil
		}
	}

	return uuid.Nil, errors.New("company ID not found in context")
}

// GetCompanyIDFromFiberContext extracts company_id from fiber context
func GetCompanyIDFromFiberContext(c *fiber.Ctx) (uuid.UUID, error) {
	user := c.Locals("user")
	if user == nil {
		return uuid.Nil, errors.New("user not found in context")
	}

	// Use type assertion to get CompanyID
	// Adjust this based on your actual User model structure
	type UserWithCompany interface {
		GetCompanyID() uuid.UUID
	}

	if userWithCompany, ok := user.(UserWithCompany); ok {
		return userWithCompany.GetCompanyID(), nil
	}

	return uuid.Nil, errors.New("company ID not available")
}

// GetUserIDFromFiberContext extracts user_id from fiber context
func GetUserIDFromFiberContext(c *fiber.Ctx) (uuid.UUID, error) {
	user := c.Locals("user")
	if user == nil {
		return uuid.Nil, errors.New("user not found in context")
	}

	type UserWithID interface {
		GetID() uuid.UUID
	}

	if userWithID, ok := user.(UserWithID); ok {
		return userWithID.GetID(), nil
	}

	return uuid.Nil, errors.New("user ID not available")
}
