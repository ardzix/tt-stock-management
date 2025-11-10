package user

import "github.com/google/uuid"

type CreateUserRequest struct {
	Email     string        `json:"email" validate:"required,email"`
	Password  string        `json:"password" validate:"required"`
	FirstName string        `json:"first_name" validate:"required"`
	LastName  string        `json:"last_name" validate:"required"`
	RoleID    uuid.NullUUID `json:"role_id"`
}

type UpdateUserRequest struct {
	Email     string        `json:"email" validate:"required,email"`
	FirstName string        `json:"first_name" validate:"required"`
	LastName  string        `json:"last_name" validate:"required"`
	RoleID    uuid.NullUUID `json:"role_id"`
}
