package company

type CreateCompanyRequest struct {
	Name    string `json:"name" validate:"required"`
	PICName string `json:"pic_name"`
	Address string `json:"address"`
	Email   string `json:"email" validate:"omitempty,email"`
	Logo    string `json:"logo"` // URL or base64 encoded image
}

type UpdateCompanyRequest struct {
	Name    string `json:"name" validate:"required"`
	PICName string `json:"pic_name"`
	Address string `json:"address"`
	Email   string `json:"email" validate:"omitempty,email"`
	Logo    string `json:"logo"` // URL or base64 encoded image
}
