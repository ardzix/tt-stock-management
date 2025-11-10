package role

import (
	"StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/model"
	"time"
)

type RoleResponse struct {
	ID          string                   `json:"id"`
	Name        string                   `json:"name"`
	Permissions []*permission.Permission `json:"permissions"`
	CreatedAt   string                   `json:"created_at"`
	UpdatedAt   string                   `json:"updated_at"`
}

func NewRoleResponse(Role *model.Role) *RoleResponse {
	return &RoleResponse{
		ID:        Role.ID.String(),
		Name:      Role.Name,
		CreatedAt: Role.CreatedAt.Format(time.DateTime),
		UpdatedAt: Role.UpdatedAt.Format(time.DateTime),
	}
}
