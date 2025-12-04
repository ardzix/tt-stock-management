package dashboard

import (
	"context"

	"github.com/google/uuid"
)

type dashboardService struct {
	repo DashboardRepository
}

func NewDashboardService(repo DashboardRepository) DashboardService {
	return &dashboardService{repo: repo}
}

func (s *dashboardService) GetOverview(ctx context.Context, companyID uuid.UUID) (*DashboardOverviewResponse, error) {
	return s.repo.GetOverview(ctx, companyID)
}

func (s *dashboardService) GetOverviewByFacility(ctx context.Context, companyID uuid.UUID, facilityID uuid.UUID) (*DashboardOverviewResponse, error) {
	return s.repo.GetOverviewByFacility(ctx, companyID, facilityID)
}

func (s *dashboardService) GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error) {
	if days < 1 {
		days = 7
	}
	if days > 90 {
		days = 90
	}
	return s.repo.GetStockMovement(ctx, companyID, days)
}

func (s *dashboardService) GetTopInboundProducts(ctx context.Context, companyID uuid.UUID, limit int) ([]TopProductResponse, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	return s.repo.GetTopProducts(ctx, companyID, "IN", limit)
}

func (s *dashboardService) GetTopOutboundProducts(ctx context.Context, companyID uuid.UUID, limit int) ([]TopProductResponse, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	return s.repo.GetTopProducts(ctx, companyID, "OUT", limit)
}

func (s *dashboardService) GetFacilityStock(ctx context.Context, companyID uuid.UUID) ([]FacilityStockResponse, error) {
	return s.repo.GetFacilityStock(ctx, companyID)
}

func (s *dashboardService) GetStockDistribution(ctx context.Context, companyID uuid.UUID) (*StockDistributionResponse, error) {
	return s.repo.GetStockDistribution(ctx, companyID)
}

func (s *dashboardService) GetTopMovingSKUs(ctx context.Context, companyID uuid.UUID, days int, limit int) ([]TopMovingSKUResponse, error) {
	if days < 1 {
		days = 30 // Default 30 days
	}
	if days > 365 {
		days = 365
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	return s.repo.GetTopMovingSKUs(ctx, companyID, days, limit)
}
