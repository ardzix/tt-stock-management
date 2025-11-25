package company

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"errors"
	"time"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyService struct {
	repository IRepository
	cfg        config.App
}

func NewCompanyService() IService {
	return &CompanyService{
		repository: NewCompanyRepository(),
		cfg:        config.GetApp(),
	}
}

func (service *CompanyService) Index(request *helper.PaginationRequest) (*helper.IndexResponse, error) {
	// Use repository here
	dtRequest := dt.Request{
		Page:          request.Page,
		PageSize:      request.PageSize,
		SearchColumns: request.SearchColumns,
		SearchValue:   request.SearchValue,
		FilterColumns: request.FilterColumns,
		FilterValue:   request.FilterValue,
		Sort:          request.Sort,
		Order:         request.Order,
	}
	paginated, err := service.repository.GetPaginated(&dtRequest)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	result := make([]*CompanyResponse, 0)
	for _, company := range paginated.Records {
		result = append(result, NewCompanyResponse(&company))
	}

	return &helper.IndexResponse{
		List: result,
		Pagination: &helper.PaginationResponse{
			TotalCount: paginated.TotalCount,
			TotalPages: paginated.TotalPages,
			Page:       paginated.Page,
			PageSize:   paginated.PageSize,
		},
	}, nil
}

func (service *CompanyService) Store(request *CreateCompanyRequest) (*CompanyResponse, error) {
	company := &model.Company{}
	if err := service.repository.FindByName(request.Name, company); err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	if company.Name != "" {
		return nil, helper.NewCustomError(400, "Company already exist")
	}

	company = &model.Company{
		Name:    request.Name,
		PICName: request.PICName,
		Address: request.Address,
		Email:   request.Email,
		Logo:    request.Logo,
	}

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(400, "Failed to begin transaction")
	}

	// save to repository
	if err := service.repository.Create(tx, company); err != nil {
		helper.Exception(err)
		return nil, err
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return nil, err
	}

	response := &CompanyResponse{
		ID:        company.ID.String(),
		Name:      company.Name,
		CreatedAt: company.CreatedAt.Format(time.DateTime),
		UpdatedAt: company.UpdatedAt.Format(time.DateTime),
	}

	return response, nil
}

func (service *CompanyService) Show(companyID uuid.UUID) (*CompanyResponse, error) {
	company := &model.Company{}
	if err := service.repository.FindById(companyID, company); err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(404, "Company not found")
	}

	return NewCompanyResponse(company), nil
}

func (service *CompanyService) Update(companyID uuid.UUID, request *UpdateCompanyRequest) (*CompanyResponse, error) {
	company := &model.Company{}
	if err := service.repository.FindById(companyID, company); err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(404, "Company not found")
	}
	companyName := &model.Company{}
	if err := service.repository.FindByName(request.Name, companyName); err != nil {
		return nil, err
	}
	if companyName.Name != "" && companyName.ID != companyID {
		return nil, helper.NewCustomError(400, "Company name already exist")
	}

	company = &model.Company{
		Name:    request.Name,
		PICName: request.PICName,
		Address: request.Address,
		Email:   request.Email,
		Logo:    request.Logo,
	}

	if err := service.repository.Update(companyID, company); err != nil {
		helper.Exception(err)
		return nil, err
	}

	result := NewCompanyResponse(company)
	return result, nil
}

func (service *CompanyService) Delete(companyID uuid.UUID) error {
	err := service.repository.Delete(companyID)
	if err != nil {
		return helper.NewCustomError(404, "Company not found")
	}
	return nil
}
