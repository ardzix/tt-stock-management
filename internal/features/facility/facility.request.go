package facility

type CreateFacilityRequest struct {
	Code    string `json:"code" validate:"required,max=50"`
	Name    string `json:"name" validate:"required,max=255"`
	Address string `json:"address"`
}

type UpdateFacilityRequest struct {
	Name    string `json:"name" validate:"required,max=255"`
	Address string `json:"address"`
	Status  string `json:"status" validate:"required,oneof=active inactive"`
}

type ListFacilityRequest struct {
	Search string `query:"search"`
	Status string `query:"status"`
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
}
