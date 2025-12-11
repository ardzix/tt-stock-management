package user

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

// Role represents user role information
type Role struct {
	ID   uuid.UUID `json:"id" example:"a1840e81-e458-49cb-b702-af0b109b61c5"`   // Role ID
	Name string    `json:"name" example:"Admin"`                                  // Role name
}

// UserResponse represents the user response data
// @Description User information with role
type UserResponse struct {
	ID        string `json:"id" example:"5aafe9fe-95c5-432f-a31d-de0ff7a196af"`   // User ID
	Email     string `json:"email" example:"user@example.com"`                   // User email
	FirstName string `json:"first_name" example:"John"`                          // User first name
	LastName  string `json:"last_name" example:"Doe"`                              // User last name
	Role      *Role  `json:"role"`                                                // User role in the company
	CreatedAt string `json:"created_at" example:"2025-12-11 10:00:00"`            // Creation timestamp
	UpdatedAt string `json:"updated_at" example:"2025-12-11 10:00:00"`            // Last update timestamp
}

func NewUserResponse(User *model.User) *UserResponse {
	var role *Role
	if User.Role != nil {
		role = &Role{ID: User.Role.ID, Name: User.Role.Name}
	}
	return &UserResponse{
		ID:        User.ID.String(),
		Email:     User.Email,
		FirstName: User.FirstName,
		LastName:  User.LastName,
		Role:      role,
		CreatedAt: User.CreatedAt.Format(time.DateTime),
		UpdatedAt: User.UpdatedAt.Format(time.DateTime),
	}
}
