package company

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID   uuid.UUID `json:"id" `
	Name string    `json:"name"`
}

type CompanyResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PICName   string `json:"pic_name"`
	Address   string `json:"address"`
	Email     string `json:"email"`
	Logo      string `json:"logo"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func NewCompanyResponse(Company *model.Company) *CompanyResponse {
	return &CompanyResponse{
		ID:        Company.ID.String(),
		Name:      Company.Name,
		PICName:   Company.PICName,
		Address:   Company.Address,
		Email:     Company.Email,
		Logo:      Company.Logo,
		CreatedAt: Company.CreatedAt.Format(time.DateTime),
		UpdatedAt: Company.UpdatedAt.Format(time.DateTime),
	}
}
