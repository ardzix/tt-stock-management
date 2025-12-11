package auth

import (
	"StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/model"

	"github.com/google/uuid"
)

type RegisterResponse struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      *Role  `json:"role"`
}

type LoginResponse struct {
	AccessToken        string `json:"access_token"`
	RefreshToken       string `json:"refresh_token"`
	ExpiresIn          int    `json:"expires_in"`
	TokenType          string `json:"token_type"`
	PendingInvitations int    `json:"pending_invitations,omitempty"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type SessionResponse struct {
	UserAgent string `json:"user_agent"`
	CreatedAt string `json:"created_at"`
	ExpiredAt string `json:"expired_at"`
}

type GetSessionResponse struct {
	ID        uuid.UUID          `json:"id"`
	FirstName string             `json:"first_name"`
	LastName  string             `json:"last_name"`
	CreatedAt string             `json:"created_at"`
	UpdatedAt string             `json:"updated_at"`
	Session   []*SessionResponse `json:"sessions,omitempty"`
	Role      *Role              `json:"role"`
}

type Role struct {
	ID          uuid.UUID                `json:"id" `
	Name        string                   `json:"name"`
	Permissions []*permission.Permission `json:"permissions"`
}
type Company struct {
	ID          uuid.UUID                `json:"id" `
	Name        string                   `json:"name"`
	Permissions []*permission.Permission `json:"permissions"`
}

func NewGetSessionResponse(user *model.User, sessions []*SessionResponse) *GetSessionResponse {
	var permissions []*permission.Permission
	roleID := user.RoleID
	roleName := "Superadmin"
	if user.Role != nil {
		roleName = user.Role.Name
		for _, rolePermission := range user.Role.Permissions {
			permissions = append(permissions, &permission.Permission{
				ID:    rolePermission.ID.String(),
				Name:  rolePermission.Name,
				Key:   rolePermission.Key,
				Group: rolePermission.Group,
			})
		}
	}

	return &GetSessionResponse{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
		Session:   sessions,
		Role: &Role{
			ID:          roleID,
			Name:        roleName,
			Permissions: permissions,
		},
	}
}
