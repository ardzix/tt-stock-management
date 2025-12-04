package dashboard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDashboardService is a mock implementation of DashboardService
type MockDashboardService struct {
	mock.Mock
}

func (m *MockDashboardService) GetOverview(ctx context.Context, companyID uuid.UUID) (*DashboardOverviewResponse, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DashboardOverviewResponse), args.Error(1)
}

func (m *MockDashboardService) GetOverviewByFacility(ctx context.Context, companyID uuid.UUID, facilityID uuid.UUID) (*DashboardOverviewResponse, error) {
	args := m.Called(ctx, companyID, facilityID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DashboardOverviewResponse), args.Error(1)
}

func (m *MockDashboardService) GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error) {
	args := m.Called(ctx, companyID, days)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]StockMovementResponse), args.Error(1)
}

func (m *MockDashboardService) GetTopInboundProducts(ctx context.Context, companyID uuid.UUID, limit int) ([]TopProductResponse, error) {
	args := m.Called(ctx, companyID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]TopProductResponse), args.Error(1)
}

func (m *MockDashboardService) GetTopOutboundProducts(ctx context.Context, companyID uuid.UUID, limit int) ([]TopProductResponse, error) {
	args := m.Called(ctx, companyID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]TopProductResponse), args.Error(1)
}

func (m *MockDashboardService) GetFacilityStock(ctx context.Context, companyID uuid.UUID) ([]FacilityStockResponse, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]FacilityStockResponse), args.Error(1)
}

func (m *MockDashboardService) GetStockDistribution(ctx context.Context, companyID uuid.UUID) (*StockDistributionResponse, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*StockDistributionResponse), args.Error(1)
}

func (m *MockDashboardService) GetTopMovingSKUs(ctx context.Context, companyID uuid.UUID, days int, limit int) ([]TopMovingSKUResponse, error) {
	args := m.Called(ctx, companyID, days, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]TopMovingSKUResponse), args.Error(1)
}

func setupTestApp(handler *DashboardHandler, companyID *uuid.UUID) *fiber.App {
	app := fiber.New()
	if companyID != nil {
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("company_id", *companyID)
			return c.Next()
		})
	}
	app.Get("/dashboard/overview", handler.GetOverview)
	app.Get("/dashboard/stock-movement", handler.GetStockMovement)
	app.Get("/dashboard/top-inbound", handler.GetTopInboundProducts)
	app.Get("/dashboard/top-outbound", handler.GetTopOutboundProducts)
	app.Get("/dashboard/facility-stock", handler.GetFacilityStock)
	app.Get("/dashboard/stock-distribution", handler.GetStockDistribution)
	app.Get("/dashboard/top-moving-skus", handler.GetTopMovingSKUs)
	return app
}

func TestNewDashboardHandler(t *testing.T) {
	mockService := new(MockDashboardService)
	handler := NewDashboardHandler(mockService)
	assert.NotNil(t, handler)
}

func TestDashboardHandler_GetOverview(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:      "success get overview",
			companyID: &companyID,
			setupMock: func(m *MockDashboardService) {
				response := &DashboardOverviewResponse{
					TotalSKUs:        10,
					TotalOnHandQty:   1000.0,
					ActiveWarehouses: 5,
					LowStockAlerts:   2,
				}
				m.On("GetOverview", mock.Anything, companyID).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "error service returns error",
			companyID: &companyID,
			setupMock: func(m *MockDashboardService) {
				m.On("GetOverview", mock.Anything, companyID).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/overview", nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestDashboardHandler_GetStockDistribution(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:      "success get stock distribution",
			companyID: &companyID,
			setupMock: func(m *MockDashboardService) {
				response := &StockDistributionResponse{
					Warehouses: []FacilityStockResponse{
						{
							FacilityID:    uuid.New().String(),
							FacilityName:  "Warehouse 1",
							TotalQty:      500.0,
							TotalSKUs:     10,
							LowStockCount: 2,
							Percentage:    50.0,
						},
					},
					TotalQty: 1000.0,
				}
				m.On("GetStockDistribution", mock.Anything, companyID).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "error service returns error",
			companyID: &companyID,
			setupMock: func(m *MockDashboardService) {
				m.On("GetStockDistribution", mock.Anything, companyID).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/stock-distribution", nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestDashboardHandler_GetTopMovingSKUs(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		queryParams    string
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:        "success get top moving SKUs",
			companyID:   &companyID,
			queryParams: "?days=30&limit=10",
			setupMock: func(m *MockDashboardService) {
				response := []TopMovingSKUResponse{
					{
						SKUCode:     "SKU001",
						SKUName:     "Product 1",
						Category:    "Electronics",
						TotalInQty:  1000.0,
						TotalOutQty: 850.0,
						NetMovement: 150.0,
						TrxCount:    25,
						OnHandQty:   500.0,
					},
				}
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 30, 10).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			queryParams:    "?days=30&limit=10",
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "error service returns error",
			companyID:   &companyID,
			queryParams: "?days=30&limit=10",
			setupMock: func(m *MockDashboardService) {
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 30, 10).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/top-moving-skus"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}


func TestDashboardHandler_GetStockMovement(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		queryParams    string
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:        "success get stock movement",
			companyID:   &companyID,
			queryParams: "?days=7",
			setupMock: func(m *MockDashboardService) {
				response := []StockMovementResponse{
					{
						Date:          "2024-01-01",
						InboundQty:    100.0,
						OutboundQty:   50.0,
						AdjustmentQty: 10.0,
					},
				}
				m.On("GetStockMovement", mock.Anything, companyID, 7).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			queryParams:    "?days=7",
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "error service returns error",
			companyID:   &companyID,
			queryParams: "?days=7",
			setupMock: func(m *MockDashboardService) {
				m.On("GetStockMovement", mock.Anything, companyID, 7).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/stock-movement"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestDashboardHandler_GetTopInboundProducts(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		queryParams    string
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:        "success get top inbound products",
			companyID:   &companyID,
			queryParams: "?limit=10",
			setupMock: func(m *MockDashboardService) {
				response := []TopProductResponse{
					{
						SKUID:    uuid.New().String(),
						SKUCode:  "SKU001",
						SKUName:  "Product 1",
						TotalQty: 100.0,
						TrxCount: 5,
					},
				}
				m.On("GetTopInboundProducts", mock.Anything, companyID, 10).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			queryParams:    "?limit=10",
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/top-inbound"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestDashboardHandler_GetTopOutboundProducts(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		queryParams    string
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:        "success get top outbound products",
			companyID:   &companyID,
			queryParams: "?limit=10",
			setupMock: func(m *MockDashboardService) {
				response := []TopProductResponse{
					{
						SKUID:    uuid.New().String(),
						SKUCode:  "SKU001",
						SKUName:  "Product 1",
						TotalQty: 50.0,
						TrxCount: 3,
					},
				}
				m.On("GetTopOutboundProducts", mock.Anything, companyID, 10).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			queryParams:    "?limit=10",
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/top-outbound"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestDashboardHandler_GetFacilityStock(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		setupMock      func(*MockDashboardService)
		expectedStatus int
	}{
		{
			name:      "success get facility stock",
			companyID: &companyID,
			setupMock: func(m *MockDashboardService) {
				response := []FacilityStockResponse{
					{
						FacilityID:    uuid.New().String(),
						FacilityName:  "Warehouse 1",
						TotalQty:      500.0,
						TotalSKUs:     10,
						LowStockCount: 2,
					},
				}
				m.On("GetFacilityStock", mock.Anything, companyID).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			setupMock:      func(m *MockDashboardService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockDashboardService)
			tt.setupMock(mockService)

			handler := NewDashboardHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/dashboard/facility-stock", nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}
