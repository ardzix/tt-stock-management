package permission

import (
	"StockManagementServer/internal/model"

	"github.com/google/uuid"
)

type Permission struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Key   string `json:"key"`
	Group string `json:"group"`
}

type PermissionGroupResponse struct {
	Group       string       `json:"group"`
	Permissions []Permission `json:"permissions"`
}

type RolePermissionResponse struct {
	RoleID      uuid.UUID   `json:"role_id"`
	Permissions []uuid.UUID `json:"permissions"`
}

func NewPermission(permission *model.Permission) *Permission {
	return &Permission{
		ID:    permission.ID.String(),
		Name:  permission.Name,
		Key:   permission.Key,
		Group: permission.Group,
	}
}

func NewRolePermissionResponse(roleID uuid.UUID, permissions []uuid.UUID) RolePermissionResponse {
	return RolePermissionResponse{
		RoleID:      roleID,
		Permissions: permissions,
	}
}
