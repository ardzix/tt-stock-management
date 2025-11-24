package helper

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"reflect"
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
// Now reads from ctx.Locals("company_id") which is set by AuthMiddleware from session
func GetCompanyIDFromFiberContext(c *fiber.Ctx) (uuid.UUID, error) {
	// First, try to get from context (set by AuthMiddleware)
	companyID := c.Locals("company_id")
	if companyID != nil {
		if id, ok := companyID.(uuid.UUID); ok && id != uuid.Nil {
			return id, nil
		}
		// Debug: log if companyID exists but type assertion failed
		fmt.Printf("DEBUG GetCompanyIDFromFiberContext: companyID type is %T, value: %+v\n", companyID, companyID)
	}

	// Check if user exists but company_id is not set
	user := c.Locals("user")
	if user != nil {
		return uuid.Nil, errors.New("company ID not found in context. Please switch to a company first using POST /api/v1/user/companies/switch")
	}

	return uuid.Nil, errors.New("company ID not found in context")
}

// GetUserIDFromFiberContext extracts user_id from fiber context
func GetUserIDFromFiberContext(c *fiber.Ctx) (uuid.UUID, error) {
	user := c.Locals("user")
	if user == nil {
		fmt.Println("DEBUG GetUserIDFromFiberContext: user not found in context")
		return uuid.Nil, errors.New("user not found in context")
	}

	// Try direct type assertion to model.User (struct)
	type UserWithID struct {
		ID uuid.UUID
	}
	
	if u, ok := user.(UserWithID); ok {
		fmt.Printf("DEBUG GetUserIDFromFiberContext: Success - UserWithID struct, ID: %s\n", u.ID)
		return u.ID, nil
	}

	// Try reflection to get ID field
	value := reflect.ValueOf(user)
	if value.Kind() == reflect.Ptr {
		value = value.Elem()
	}
	if value.Kind() == reflect.Struct {
		idField := value.FieldByName("ID")
		if idField.IsValid() && idField.Type() == reflect.TypeOf(uuid.UUID{}) {
			id := idField.Interface().(uuid.UUID)
			fmt.Printf("DEBUG GetUserIDFromFiberContext: Success via reflection, ID: %s\n", id)
			return id, nil
		}
	}

	// Debug: log the actual type of user
	fmt.Printf("DEBUG GetUserIDFromFiberContext: FAILED - user type is %T\n", user)
	return uuid.Nil, errors.New("user ID not available - type assertion failed")
}
