package user

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IHandler interface {
	Index(ctx *fiber.Ctx) error
	Store(ctx *fiber.Ctx) error
	Show(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
}

type IService interface {
	Index(request *helper.PaginationRequest, companyID uuid.UUID) (*helper.IndexResponse, error)
	Store(request *CreateUserRequest, companyID uuid.UUID) (*UserResponse, error)
	Update(userID uuid.UUID, request *UpdateUserRequest, companyID uuid.UUID) (*UserResponse, error)
	Show(userID uuid.UUID, companyID uuid.UUID) (*UserResponse, error)
	Delete(userID uuid.UUID, companyID uuid.UUID) error
}

type IRepository interface {
	GetPaginated(*dt.Request, uuid.UUID) (dt.PaginatedResponse[model.User], error)
	FindById(userID uuid.UUID, user *model.User) error
	FindByEmail(email string, user *model.User) error
	Create(tx interface{}, user *model.User) error
	Update(userID uuid.UUID, user *model.User) error
	Delete(userID uuid.UUID) error
	UpdateUserCompanyRole(ctx context.Context, userID, companyID, roleID uuid.UUID) error
	HasAccessToCompany(ctx context.Context, userID, companyID uuid.UUID) (bool, error)
}
