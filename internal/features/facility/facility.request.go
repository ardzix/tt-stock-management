package facility

type CreateFacilityRequest struct {
	Code     string  `json:"code" validate:"required,max=50"`
	Name     string  `json:"name" validate:"required,max=255"`
	Address  string  `json:"address"`
	City     string  `json:"city" validate:"max=100"`
	Capacity float64 `json:"capacity" validate:"gte=0"`
	Status   string  `json:"status" validate:"omitempty,oneof=active inactive"` // Optional, defaults to "active"
}

type UpdateFacilityRequest struct {
	Code     string  `json:"code" validate:"omitempty,max=50"` // Optional, but if provided must be unique
	Name     string  `json:"name" validate:"required,max=255"`
	Address  string  `json:"address"`
	City     string  `json:"city" validate:"max=100"`
	Capacity float64 `json:"capacity" validate:"gte=0"`
	Status   string  `json:"status" validate:"required,oneof=active inactive"`
}

type ListFacilityRequest struct {
	Search string `query:"search"`
	Status string `query:"status"`
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
}
