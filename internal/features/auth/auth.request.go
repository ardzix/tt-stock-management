package auth

import (
	"StockManagementServer/pkg/helper"
	"encoding/json"
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type RegisterCompanyRequest struct {
	Name string `json:"name" validate:"required"`
}

type RegisterRequest struct {
	Email       string                  `json:"email" validate:"required,email"`
	Password    string                  `json:"password" validate:"required"`
	FirstName   string                  `json:"first_name" validate:"required"`
	LastName    string                  `json:"last_name" validate:"required"`
	RoleID      uuid.UUID               `json:"role_id" validate:"required"`
	CompanyID   uuid.UUID               `json:"company_id"`
	CompanyData *RegisterCompanyRequest `json:"company,omitempty"`
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func ValidateLogin(jsonString string) (*LoginRequest, error) {
	validator := validator.New()
	request := &LoginRequest{}
	if err := json.Unmarshal([]byte(jsonString), &request); err != nil {
		helper.Exception(err)
		return nil, errors.New("failed decode payload")
	}

	if err := validator.Struct(request); err != nil {
		helper.Exception(err)
		errMsg := loginErrorMessage(err)
		err = errors.New(errMsg)
		return nil, err
	}

	return request, nil
}

func loginErrorMessage(err error) string {
	var messages []string
	var emailError, passwordError bool

	for _, e := range err.(validator.ValidationErrors) {
		switch e.Field() {
		case "Email":
			if e.Tag() == "required" {
				emailError = true
			} else if e.Tag() == "email" {
				messages = append(messages, "The email format is invalid")
			}
		case "Password":
			if e.Tag() == "required" {
				passwordError = true
			}
		}
	}

	if emailError && passwordError {
		return "The email and password is required"
	}

	if emailError {
		messages = append(messages, "The email is required")
	}
	if passwordError {
		messages = append(messages, "The password is required")
	}

	return strings.Join(messages, ", ")
}

type EncryptedRequest struct {
	Payload string `json:"payload" validate:"required"`
}
