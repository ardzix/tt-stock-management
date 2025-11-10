package permission

import (
	"StockManagementServer/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IHandler interface {
	Index(ctx *fiber.Ctx) error
	Store(ctx *fiber.Ctx) error
}

type IService interface {
	Store(request *RolePermissionRequest) (*RolePermissionResponse, error)
	GetGroupedPermissions() ([]PermissionGroupResponse, error)
}

type IRepository interface {
	Create(permission []*model.RolePermission) error
	Delete(roleID uuid.UUID) error
	FindAll() ([]model.Permission, error)
}
