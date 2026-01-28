package facility_sku

import (
	"StockManagementServer/internal/model"
	"context"
	"errors"
	"fmt"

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

	// Verify facility belongs to company (use company_id from facility, not from session)
	// This ensures data consistency even if user switches company
	facilityCompanyID, err := s.repo.GetFacilityCompanyID(ctx, facilityID)
	if err != nil {
		return nil, errors.New("facility not found")
	}

	// Verify that user's session company matches facility's company
	if facilityCompanyID != companyID {
		return nil, errors.New("facility does not belong to your active company")
	}

	// Use facility's company_id (should be same as session company_id after check above)
	actualCompanyID := facilityCompanyID

	// Validate: high_stock_threshold must be >= low_stock_threshold
	if req.HighStockThreshold < req.LowStockThreshold {
		return nil, errors.New("high_stock_threshold must be greater than or equal to low_stock_threshold")
	}

	// Check if already assigned - use facilityCompanyID to find existing data
	fmt.Printf("DEBUG AssignSKU: Calling FindByFacilityAndSKU with FacilityID=%s, SkuID=%s, FacilityCompanyID=%s\n", facilityID, skuID, facilityCompanyID)
	existing, err := s.repo.FindByFacilityAndSKU(ctx, facilityID, skuID, facilityCompanyID)
	fmt.Printf("DEBUG AssignSKU: FindByFacilityAndSKU returned - existing=%v, err=%v\n", existing, err)
	if err != nil {
		fmt.Printf("DEBUG AssignSKU: Error from FindByFacilityAndSKU - %v\n", err)
		return nil, err
	}
	if existing != nil {
		fmt.Printf("DEBUG AssignSKU: SKU already assigned! Existing ID=%s, CompanyID=%s, FacilityID=%s, SkuId=%s\n",
			existing.ID, existing.CompanyID, existing.FacilityID, existing.SkuId)
		return nil, errors.New("SKU already assigned to this facility")
	}
	fmt.Printf("DEBUG AssignSKU: No existing assignment found, proceeding with creation\n")

	fs := &model.FacilitySKU{
		CompanyID:          actualCompanyID,
		FacilityID:         facilityID,
		SkuId:              skuID,
		Description:        req.Description,
		LowStockThreshold:  req.LowStockThreshold,
		HighStockThreshold: req.HighStockThreshold,
		Status:             "active",
	}

	fmt.Printf("DEBUG AssignSKU: About to create FacilitySKU - CompanyID=%s, FacilityID=%s, SkuID=%s, Threshold=%f\n",
		fs.CompanyID, fs.FacilityID, fs.SkuId, fs.LowStockThreshold)

	if err := s.repo.Create(ctx, fs); err != nil {
		fmt.Printf("DEBUG AssignSKU: Create failed - Error=%v\n", err)
		return nil, err
	}

	fmt.Printf("DEBUG AssignSKU: Create succeeded - FacilitySKU ID=%s\n", fs.ID)

	// Reload with SKU relation
	fs, _ = s.repo.FindByID(ctx, fs.ID, actualCompanyID)
	return ToFacilitySKUResponse(fs), nil
}

func (s *facilitySKUService) ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID, req *ListFacilitySKURequest) (*ListFacilitySKUResponse, error) {
	// Get facility's company_id to ensure we query with correct company_id
	facilityCompanyID, err := s.repo.GetFacilityCompanyID(ctx, facilityID)
	if err != nil {
		// Facility not found, return empty
		return &ListFacilitySKUResponse{
			Data:       []FacilitySKUResponse{},
			Total:      0,
			Page:       req.Page,
			Limit:      req.Limit,
			TotalPages: 0,
		}, nil
	}

	// Verify that user's session company matches facility's company
	if facilityCompanyID != companyID {
		// User's session company doesn't match facility's company
		// Return empty for security
		return &ListFacilitySKUResponse{
			Data:       []FacilitySKUResponse{},
			Total:      0,
			Page:       req.Page,
			Limit:      req.Limit,
			TotalPages: 0,
		}, nil
	}

	// Use facility's company_id for query (should be same as session company_id after check above)
	list, total, err := s.repo.ListByFacility(ctx, facilityID, facilityCompanyID, req)
	if err != nil {
		return nil, err
	}

	responses := make([]FacilitySKUResponse, 0, len(list))
	for _, fs := range list {
		responses = append(responses, *ToFacilitySKUResponse(&fs))
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &ListFacilitySKUResponse{
		Data:       responses,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *facilitySKUService) UpdateThreshold(ctx context.Context, facilityID, skuID, companyID uuid.UUID, req *UpdateThresholdRequest) (*FacilitySKUResponse, error) {
	// Validate: high_stock_threshold must be >= low_stock_threshold
	if req.HighStockThreshold < req.LowStockThreshold {
		return nil, errors.New("high_stock_threshold must be greater than or equal to low_stock_threshold")
	}

	fs, err := s.repo.FindByFacilityAndSKU(ctx, facilityID, skuID, companyID)
	if err != nil {
		return nil, err
	}
	if fs == nil {
		return nil, errors.New("SKU assignment not found")
	}

	fs.Description = req.Description
	fs.LowStockThreshold = req.LowStockThreshold
	fs.HighStockThreshold = req.HighStockThreshold
	fs.Status = req.Status

	if err := s.repo.Update(ctx, fs); err != nil {
		return nil, err
	}

	return ToFacilitySKUResponse(fs), nil
}

func (s *facilitySKUService) UnassignSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) error {
	// Get facility's company_id to ensure we use correct company_id
	facilityCompanyID, err := s.repo.GetFacilityCompanyID(ctx, facilityID)
	if err != nil {
		return errors.New("facility not found")
	}

	// Verify that user's session company matches facility's company
	if facilityCompanyID != companyID {
		return errors.New("facility does not belong to your active company")
	}

	// Use facilityCompanyID to find the assignment
	fs, err := s.repo.FindByFacilityAndSKU(ctx, facilityID, skuID, facilityCompanyID)
	if err != nil {
		return err
	}
	if fs == nil {
		return errors.New("SKU assignment not found")
	}

	return s.repo.Delete(ctx, fs.ID, facilityCompanyID)
}
