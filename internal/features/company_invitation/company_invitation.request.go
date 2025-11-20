package company_invitation

type CreateInvitationRequest struct {
	Email  string `json:"email" validate:"required,email"`
	RoleID string `json:"role_id" validate:"required,uuid"`
}

type AcceptInvitationRequest struct {
	Token string `json:"token" validate:"required"`
}

