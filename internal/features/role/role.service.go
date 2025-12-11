package role

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"time"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"
)

type RoleService struct {
	repository IRepository
	cfg        config.App
}

func (service *RoleService) Index(request *helper.PaginationRequest) (*helper.IndexResponse, error) {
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

	result := make([]*RoleResponse, 0)
	for _, role := range paginated.Records {
		var permissions []*permission.Permission
		for _, rolePermission := range role.Permissions {
			permissions = append(permissions, &permission.Permission{
				ID:    rolePermission.ID.String(),
				Name:  rolePermission.Name,
				Key:   rolePermission.Key,
				Group: rolePermission.Group,
			})
		}

		result = append(result, &RoleResponse{
			ID:          role.ID.String(),
			Name:        role.Name,
			Permissions: permissions,
			CreatedAt:   role.CreatedAt.Format(time.DateTime),
			UpdatedAt:   role.UpdatedAt.Format(time.DateTime),
		})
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

func (service *RoleService) Show(id uuid.UUID) (*RoleResponse, error) {
	role := &model.Role{}
	if err := service.repository.FindById(id, role); err != nil {
		helper.Exception(err)
		return nil, err
	}

	return NewRoleResponse(role), nil
}

func NewRoleService() IService {
	return &RoleService{
		repository: NewRoleRepository(),
		cfg:        config.GetApp(),
	}
}
