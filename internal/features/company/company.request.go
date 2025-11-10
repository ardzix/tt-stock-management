package company

type CreateCompanyRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdateCompanyRequest struct {
	Name string `json:"name" validate:"required"`
}
