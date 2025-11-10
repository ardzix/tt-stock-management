package company

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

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
	Index(request *helper.PaginationRequest) (*helper.IndexResponse, error)
	Store(request *CreateCompanyRequest) (*CompanyResponse, error)
	Update(companyID uuid.UUID, request *UpdateCompanyRequest) (*CompanyResponse, error)
	Show(companyID uuid.UUID) (*CompanyResponse, error)
	Delete(companyID uuid.UUID) error
}

type IRepository interface {
	GetPaginated(*dt.Request) (dt.PaginatedResponse[model.Company], error)
	FindById(companyID uuid.UUID, company *model.Company) error
	FindByName(name string, company *model.Company) error
	Create(tx interface{}, company *model.Company) error
	Update(modelID uuid.UUID, company *model.Company) error
	Delete(modelID uuid.UUID) error
}
