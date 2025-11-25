package vehicle

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
)

type vehicleService struct {
	repo VehicleRepository
}

func NewVehicleService(repo VehicleRepository) VehicleService {
	return &vehicleService{repo: repo}
}

func (s *vehicleService) Create(ctx context.Context, companyID, userID uuid.UUID, req *CreateVehicleRequest) (*VehicleResponse, error) {
	// Parse facility_id
	facilityID, err := uuid.Parse(req.FacilityID)
	if err != nil {
		return nil, errors.New("invalid facility ID")
	}

	// Check if vehicle_id already exists
	existing, err := s.repo.FindByVehicleID(ctx, req.VehicleID, companyID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("vehicle ID already exists in your company")
	}

	// Check if license_plate already exists
	existing, err = s.repo.FindByLicensePlate(ctx, req.LicensePlate, companyID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("license plate already exists in your company")
	}

	vehicle := &model.Vehicle{
		CompanyID:    companyID,
		FacilityID:   facilityID,
		VehicleID:    req.VehicleID,
		LicensePlate: req.LicensePlate,
		Type:         req.Type,
		Capacity:     req.Capacity,
		Status:       "active",
	}

	if err := s.repo.Create(ctx, vehicle); err != nil {
		return nil, err
	}

	// Reload with facility
	vehicle, _ = s.repo.FindByID(ctx, vehicle.ID, companyID)
	return ToVehicleResponse(vehicle), nil
}

func (s *vehicleService) GetByID(ctx context.Context, id, companyID uuid.UUID) (*VehicleResponse, error) {
	vehicle, err := s.repo.FindByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}
	if vehicle == nil {
		return nil, errors.New("vehicle not found")
	}
	return ToVehicleResponse(vehicle), nil
}

func (s *vehicleService) ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]VehicleResponse, error) {
	vehicles, err := s.repo.FindByFacility(ctx, facilityID, companyID)
	if err != nil {
		return nil, err
	}

	result := make([]VehicleResponse, 0, len(vehicles))
	for _, v := range vehicles {
		result = append(result, *ToVehicleResponse(v))
	}
	return result, nil
}

func (s *vehicleService) List(ctx context.Context, req *ListVehicleRequest, companyID uuid.UUID) (*ListVehicleResponse, error) {
	vehicles, total, err := s.repo.List(ctx, req, companyID)
	if err != nil {
		return nil, err
	}

	data := make([]VehicleResponse, 0, len(vehicles))
	for _, v := range vehicles {
		data = append(data, *ToVehicleResponse(v))
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &ListVehicleResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *vehicleService) Update(ctx context.Context, id, companyID uuid.UUID, req *UpdateVehicleRequest) (*VehicleResponse, error) {
	vehicle, err := s.repo.FindByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}
	if vehicle == nil {
		return nil, errors.New("vehicle not found")
	}

	// Parse facility_id
	facilityID, err := uuid.Parse(req.FacilityID)
	if err != nil {
		return nil, errors.New("invalid facility ID")
	}

	// Check if vehicle_id already exists (excluding current vehicle)
	if req.VehicleID != vehicle.VehicleID {
		existing, err := s.repo.FindByVehicleID(ctx, req.VehicleID, companyID)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, errors.New("vehicle ID already exists in your company")
		}
	}

	// Check if license_plate already exists (excluding current vehicle)
	if req.LicensePlate != vehicle.LicensePlate {
		existing, err := s.repo.FindByLicensePlate(ctx, req.LicensePlate, companyID)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, errors.New("license plate already exists in your company")
		}
	}

	vehicle.FacilityID = facilityID
	vehicle.VehicleID = req.VehicleID
	vehicle.LicensePlate = req.LicensePlate
	vehicle.Type = req.Type
	vehicle.Capacity = req.Capacity
	vehicle.Status = req.Status

	if err := s.repo.Update(ctx, vehicle); err != nil {
		return nil, err
	}

	return ToVehicleResponse(vehicle), nil
}

func (s *vehicleService) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	vehicle, err := s.repo.FindByID(ctx, id, companyID)
	if err != nil {
		return err
	}
	if vehicle == nil {
		return errors.New("vehicle not found")
	}

	return s.repo.Delete(ctx, id, companyID)
}

