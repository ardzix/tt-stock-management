package user

// CreateUserRequest represents the request body for creating a user
// @Description Request body for creating a new user in company
type CreateUserRequest struct {
	// User email address
	// @Example user@example.com
	Email string `json:"email" validate:"required,email" example:"user@example.com"`
	
	// User password
	// @Example SecurePassword123!
	Password string `json:"password" validate:"required" example:"SecurePassword123!"`
	
	// User first name
	// @Example John
	FirstName string `json:"first_name" validate:"required" example:"John"`
	
	// User last name
	// @Example Doe
	LastName string `json:"last_name" validate:"required" example:"Doe"`
	
	// Role ID (must belong to the company)
	// @Example a1840e81-e458-49cb-b702-af0b109b61c5
	RoleID string `json:"role_id" validate:"required,uuid" example:"a1840e81-e458-49cb-b702-af0b109b61c5"`
}

// UpdateUserRequest represents the request body for updating a user
// @Description Request body for updating user information
type UpdateUserRequest struct {
	// User email address
	// @Example user@example.com
	Email string `json:"email" validate:"required,email" example:"user@example.com"`
	
	// User first name
	// @Example John
	FirstName string `json:"first_name" validate:"required" example:"John"`
	
	// User last name
	// @Example Doe
	LastName string `json:"last_name" validate:"required" example:"Doe"`
	
	// Role ID (optional, must belong to the company if provided)
	// @Example a1840e81-e458-49cb-b702-af0b109b61c5
	RoleID string `json:"role_id,omitempty" validate:"omitempty,uuid" example:"a1840e81-e458-49cb-b702-af0b109b61c5"`
}
