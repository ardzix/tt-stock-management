package user

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID   uuid.UUID `json:"id" `
	Name string    `json:"name"`
}

type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      *Role  `json:"role"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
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
