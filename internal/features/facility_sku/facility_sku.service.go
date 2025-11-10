package facility_sku

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
)

type facilitySKUService struct {
	repo FacilitySKURepository
}

func NewFacilitySKUService(repo FacilitySKURepository) FacilitySKUService {
	return &facilitySKUService{repo: repo}
}

func (s *facilitySKUService) AssignSKU(ctx context.Context, facilityID, companyID uuid.UUID, req *AssignSKURequest) (*FacilitySKUResponse, error) {
	skuID, err := uuid.Parse(req.SKUID)
	if err != nil {
		return nil, errors.New("invalid SKU ID")
	}

	// Check if already assigned
	existing, err := s.repo.FindByFacilityAndSKU(ctx, facilityID, skuID, companyID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("SKU already assigned to this facility")
	}

	fs := &model.FacilitySKU{
		CompanyID:         companyID,
		FacilityID:        facilityID,
		SKUID:             skuID,
		LowStockThreshold: req.LowStockThreshold,
		Status:            "active",
	}

	if err := s.repo.Create(ctx, fs); err != nil {
		return nil, err
	}

	// Reload with SKU relation
	fs, _ = s.repo.FindByID(ctx, fs.ID, companyID)
	return ToFacilitySKUResponse(fs), nil
}

func (s *facilitySKUService) ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]FacilitySKUResponse, error) {
	list, err := s.repo.ListByFacility(ctx, facilityID, companyID)
	if err != nil {
		return nil, err
	}

	responses := make([]FacilitySKUResponse, 0, len(list))
	for _, fs := range list {
		responses = append(responses, *ToFacilitySKUResponse(&fs))
	}

	return responses, nil
}

func (s *facilitySKUService) UpdateThreshold(ctx context.Context, facilityID, skuID, companyID uuid.UUID, req *UpdateThresholdRequest) (*FacilitySKUResponse, error) {
	fs, err := s.repo.FindByFacilityAndSKU(ctx, facilityID, skuID, companyID)
	if err != nil {
		return nil, err
	}
	if fs == nil {
		return nil, errors.New("SKU assignment not found")
	}

	fs.LowStockThreshold = req.LowStockThreshold
	fs.Status = req.Status

	if err := s.repo.Update(ctx, fs); err != nil {
		return nil, err
	}

	return ToFacilitySKUResponse(fs), nil
}

func (s *facilitySKUService) UnassignSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) error {
	fs, err := s.repo.FindByFacilityAndSKU(ctx, facilityID, skuID, companyID)
	if err != nil {
		return err
	}
	if fs == nil {
		return errors.New("SKU assignment not found")
	}

	return s.repo.Delete(ctx, fs.ID, companyID)
}
