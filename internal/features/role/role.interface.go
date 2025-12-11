package role

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IHandler interface {
	Index(ctx *fiber.Ctx) error
	Show(ctx *fiber.Ctx) error
}

type IService interface {
	Index(request *helper.PaginationRequest) (*helper.IndexResponse, error)
	Show(id uuid.UUID) (*RoleResponse, error)
}

type IRepository interface {
	GetPaginated(*dt.Request) (dt.PaginatedResponse[model.Role], error)
	FindById(id uuid.UUID, role *model.Role) error
	FindByNameAndCompany(name string, companyID uuid.UUID, role *model.Role) error // Deprecated: use FindByName instead
	FindByName(name string, role *model.Role) error
	Create(role *model.Role) error
	Update(id uuid.UUID, role *model.Role) error
	Delete(id uuid.UUID) error
}
