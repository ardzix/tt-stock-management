package user_company

type SwitchCompanyRequest struct {
	CompanyID string `json:"company_id" validate:"required,uuid"`
}

