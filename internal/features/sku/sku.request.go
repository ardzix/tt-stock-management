package sku

// CreateSKURequest represents the request to create a new SKU
type CreateSKURequest struct {
	SKUCode     string `json:"sku_code" validate:"required,max=100"`
	Name        string `json:"name" validate:"required,max=255"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Unit        string `json:"unit" validate:"required,max=50"`
}

// UpdateSKURequest represents the request to update an existing SKU
type UpdateSKURequest struct {
	Name        string `json:"name" validate:"required,max=255"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Unit        string `json:"unit" validate:"required,max=50"`
	Status      string `json:"status" validate:"required,oneof=active inactive"`
}

// ListSKURequest represents query parameters for listing SKUs
type ListSKURequest struct {
	Search string `query:"search"`
	Status string `query:"status"`
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
}
