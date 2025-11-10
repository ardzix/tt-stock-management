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
	Name      string `json:"email"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func NewCompanyResponse(Company *model.Company) *CompanyResponse {
	return &CompanyResponse{
		ID:        Company.ID.String(),
		Name:      Company.Name,
		CreatedAt: Company.CreatedAt.Format(time.DateTime),
		UpdatedAt: Company.UpdatedAt.Format(time.DateTime),
	}
}
