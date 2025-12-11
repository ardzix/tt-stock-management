package auth

type RegisterCompanyRequest struct {
	Name string `json:"name" validate:"required"`
}

type RegisterRequest struct {
	Email       string                  `json:"email" validate:"required,email"`
	Password    string                  `json:"password" validate:"required"`
	FirstName   string                  `json:"first_name" validate:"required"`
	LastName    string                  `json:"last_name" validate:"required"`
	CompanyData *RegisterCompanyRequest `json:"company,omitempty"` // Optional: jika ada, akan create company baru dan user jadi Admin
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email" example:"user@example.com"`
	Password string `json:"password" validate:"required" example:"yourpassword"`
}

