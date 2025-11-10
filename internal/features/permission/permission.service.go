package permission

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/google/uuid"
)

type PermissionService struct {
	repository IRepository
	cfg        config.App
}

func (service *PermissionService) Store(request *RolePermissionRequest) (*RolePermissionResponse, error) {
	err := service.repository.Delete(request.RoleID)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	permissions := []*model.RolePermission{}
	permissionIDs := []uuid.UUID{}
	for _, v := range request.PermissionIDs {
		Permission := &model.RolePermission{
			RoleID:       request.RoleID,
			PermissionID: v,
		}
		permissions = append(permissions, Permission)
		permissionIDs = append(permissionIDs, v)
	}

	err = service.repository.Create(permissions)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	var result *RolePermissionResponse
	if len(permissions) > 0 {
		rp := NewRolePermissionResponse(request.RoleID, permissionIDs)
		result = &rp
	}

	return result, nil
}

func (service *PermissionService) GetGroupedPermissions() ([]PermissionGroupResponse, error) {
	permissions, err := service.repository.FindAll()
	if err != nil {
		return nil, err
	}

	groupedMap := make(map[string][]Permission)
	for _, p := range permissions {
		groupedMap[p.Group] = append(groupedMap[p.Group], *NewPermission(&p))
	}

	var result []PermissionGroupResponse
	for groupName, perms := range groupedMap {
		result = append(result, PermissionGroupResponse{
			Group:       groupName,
			Permissions: perms,
		})
	}

	return result, nil
}

func NewPermissionService() IService {
	return &PermissionService{
		repository: NewPermissionRepository(),
		cfg:        config.GetApp(),
	}
}
