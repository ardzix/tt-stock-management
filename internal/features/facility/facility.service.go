package facility

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
)

type facilityService struct {
	repo FacilityRepository
}

func NewFacilityService(repo FacilityRepository) FacilityService {
	return &facilityService{repo: repo}
}

func (s *facilityService) Create(ctx context.Context, companyID uuid.UUID, req *CreateFacilityRequest) (*FacilityResponse, error) {
	existing, err := s.repo.FindByCode(ctx, req.Code, companyID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("facility code already exists in your company")
	}

	// Set status: use provided status or default to "active"
	status := req.Status
	if status == "" {
		status = "active"
	}

	facility := &model.Facility{
		CompanyID: companyID,
		Code:      req.Code,
		Name:      req.Name,
		Address:   req.Address,
		City:      req.City,
		Capacity:  req.Capacity,
		Status:    status,
	}

	if err := s.repo.Create(ctx, facility); err != nil {
		return nil, err
	}

	return ToFacilityResponse(facility), nil
}

func (s *facilityService) GetByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*FacilityResponse, error) {
	facility, err := s.repo.FindByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}
	if facility == nil {
		return nil, errors.New("facility not found")
	}

	return ToFacilityResponse(facility), nil
}

func (s *facilityService) List(ctx context.Context, companyID uuid.UUID, req *ListFacilityRequest) (*ListFacilityResponse, error) {
	// Store original values before repository modifies them
	originalPage := req.Page
	originalLimit := req.Limit
	
	facilities, total, err := s.repo.List(ctx, companyID, req)
	if err != nil {
		return nil, err
	}

	responses := make([]FacilityResponse, 0, len(facilities))
	for _, f := range facilities {
		responses = append(responses, *ToFacilityResponse(&f))
	}

	// Use the limit from request (may have been modified by repository)
	limit := req.Limit
	if limit < 1 {
		limit = 10 // Default limit
	}
	
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &ListFacilityResponse{
		Data:       responses,
		Total:      total,
		Page:       originalPage,
		Limit:      originalLimit,
		TotalPages: totalPages,
	}, nil
}

func (s *facilityService) Update(ctx context.Context, id uuid.UUID, companyID uuid.UUID, req *UpdateFacilityRequest) (*FacilityResponse, error) {
	facility, err := s.repo.FindByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}
	if facility == nil {
		return nil, errors.New("facility not found")
	}

	// If code is provided and different, check for duplicates
	if req.Code != "" && req.Code != facility.Code {
		existing, err := s.repo.FindByCode(ctx, req.Code, companyID)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, errors.New("facility code already exists in your company")
		}
		facility.Code = req.Code
	}

	facility.Name = req.Name
	facility.Address = req.Address
	facility.City = req.City
	facility.Capacity = req.Capacity
	facility.Status = req.Status

	if err := s.repo.Update(ctx, facility); err != nil {
		return nil, err
	}

	return ToFacilityResponse(facility), nil
}

func (s *facilityService) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	facility, err := s.repo.FindByID(ctx, id, companyID)
	if err != nil {
		return err
	}
	if facility == nil {
		return errors.New("facility not found")
	}

	// Prevent deleting facility that still has stock on hand
	hasStock, err := s.repo.HasStock(ctx, id, companyID)
	if err != nil {
		return err
	}
	if hasStock {
		return errors.New("cannot delete facility with existing stock")
	}

	return s.repo.Delete(ctx, id, companyID)
}
