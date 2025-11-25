package vehicle

type CreateVehicleRequest struct {
	FacilityID   string  `json:"facility_id" validate:"required,uuid"`
	VehicleID    string  `json:"vehicle_id" validate:"required,max=100"`
	LicensePlate string  `json:"license_plate" validate:"required,max=50"`
	Type         string  `json:"type" validate:"required,oneof=Truck Van Pickup"`
	Capacity     float64 `json:"capacity" validate:"gte=0"`
}

type UpdateVehicleRequest struct {
	FacilityID   string  `json:"facility_id" validate:"required,uuid"`
	VehicleID    string  `json:"vehicle_id" validate:"required,max=100"`
	LicensePlate string  `json:"license_plate" validate:"required,max=50"`
	Type         string  `json:"type" validate:"required,oneof=Truck Van Pickup"`
	Capacity     float64 `json:"capacity" validate:"gte=0"`
	Status       string  `json:"status" validate:"required,oneof=active inactive"`
}

type ListVehicleRequest struct {
	FacilityID string `query:"facility_id"`
	Type       string `query:"type"`
	Status     string `query:"status"`
	Search     string `query:"search"` // Search by vehicle_id or license_plate
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

