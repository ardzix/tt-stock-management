package company_invitation

type InvitationResponse struct {
	ID          string  `json:"id"`
	CompanyID   string  `json:"company_id"`
	CompanyName string  `json:"company_name"`
	Email       string  `json:"email"`
	RoleID      string  `json:"role_id"`
	RoleName    string  `json:"role_name"`
	Token       string  `json:"token"`
	Status      string  `json:"status"`
	ExpiresAt   string  `json:"expires_at"`
	AcceptedAt  *string `json:"accepted_at,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

type InvitationsListResponse struct {
	Invitations []InvitationResponse `json:"invitations"`
}

