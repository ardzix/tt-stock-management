package auth

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IHandler interface {
	Register(ctx *fiber.Ctx) error
	Login(ctx *fiber.Ctx) error
	GetSession(ctx *fiber.Ctx) error
	RefreshToken(ctx *fiber.Ctx) error
	UpdatePassword(ctx *fiber.Ctx) error
}

type IService interface {
	Register(request *RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, request *LoginRequest) (*LoginResponse, error)
	GetSession(userID uuid.UUID, companyID uuid.UUID) (*GetSessionResponse, error)
	RefreshToken(ctx context.Context, request *RefreshTokenRequest) (*LoginResponse, error)
	UpdatePassword(userID uuid.UUID, request *UpdatePasswordRequest) error
}

type IRepository interface {
	FindById(userID uuid.UUID, user *model.User, preload bool) error
	Create(tx interface{}, user *model.User) error
	FindByEmail(email string, user *model.User) error
	Update(tx interface{}, userID uuid.UUID, user *model.User) error
}
