package user_company

type CompanyItem struct {
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
	RoleID      string `json:"role_id"`
	RoleName    string `json:"role_name"`
	IsDefault   bool   `json:"is_default"`
}

type UserCompaniesResponse struct {
	Companies []CompanyItem `json:"companies"`
}

