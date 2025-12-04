package dashboard

import (
	"context"

	"github.com/google/uuid"
)

type DashboardRepository interface {
	GetOverview(ctx context.Context, companyID uuid.UUID) (*DashboardOverviewResponse, error)
	GetOverviewByFacility(ctx context.Context, companyID uuid.UUID, facilityID uuid.UUID) (*DashboardOverviewResponse, error)
	GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error)
	GetTopProducts(ctx context.Context, companyID uuid.UUID, trxType string, limit int) ([]TopProductResponse, error)
	GetFacilityStock(ctx context.Context, companyID uuid.UUID) ([]FacilityStockResponse, error)
	GetStockDistribution(ctx context.Context, companyID uuid.UUID) (*StockDistributionResponse, error)
	GetTopMovingSKUs(ctx context.Context, companyID uuid.UUID, days int, limit int) ([]TopMovingSKUResponse, error)
}

type DashboardService interface {
	GetOverview(ctx context.Context, companyID uuid.UUID) (*DashboardOverviewResponse, error)
	GetOverviewByFacility(ctx context.Context, companyID uuid.UUID, facilityID uuid.UUID) (*DashboardOverviewResponse, error)
	GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error)
	GetTopInboundProducts(ctx context.Context, companyID uuid.UUID, limit int) ([]TopProductResponse, error)
	GetTopOutboundProducts(ctx context.Context, companyID uuid.UUID, limit int) ([]TopProductResponse, error)
	GetFacilityStock(ctx context.Context, companyID uuid.UUID) ([]FacilityStockResponse, error)
	GetStockDistribution(ctx context.Context, companyID uuid.UUID) (*StockDistributionResponse, error)
	GetTopMovingSKUs(ctx context.Context, companyID uuid.UUID, days int, limit int) ([]TopMovingSKUResponse, error)
}
