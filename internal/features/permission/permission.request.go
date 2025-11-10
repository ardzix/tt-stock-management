package permission

import "github.com/google/uuid"

type RolePermissionRequest struct {
	RoleID        uuid.UUID   `json:"role_id" required:"true"`
	PermissionIDs []uuid.UUID `json:"permission_ids" required:"true"`
}
