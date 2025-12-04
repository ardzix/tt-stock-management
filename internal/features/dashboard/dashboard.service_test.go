package dashboard

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDashboardRepository is a mock implementation of DashboardRepository
type MockDashboardRepository struct {
	mock.Mock
}

func (m *MockDashboardRepository) GetOverview(ctx context.Context, companyID uuid.UUID) (*DashboardOverviewResponse, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DashboardOverviewResponse), args.Error(1)
}

func (m *MockDashboardRepository) GetOverviewByFacility(ctx context.Context, companyID uuid.UUID, facilityID uuid.UUID) (*DashboardOverviewResponse, error) {
	args := m.Called(ctx, companyID, facilityID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DashboardOverviewResponse), args.Error(1)
}

func (m *MockDashboardRepository) GetStockMovement(ctx context.Context, companyID uuid.UUID, days int) ([]StockMovementResponse, error) {
	args := m.Called(ctx, companyID, days)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]StockMovementResponse), args.Error(1)
}

func (m *MockDashboardRepository) GetTopProducts(ctx context.Context, companyID uuid.UUID, trxType string, limit int) ([]TopProductResponse, error) {
	args := m.Called(ctx, companyID, trxType, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]TopProductResponse), args.Error(1)
}

func (m *MockDashboardRepository) GetFacilityStock(ctx context.Context, companyID uuid.UUID) ([]FacilityStockResponse, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]FacilityStockResponse), args.Error(1)
}

func (m *MockDashboardRepository) GetStockDistribution(ctx context.Context, companyID uuid.UUID) (*StockDistributionResponse, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*StockDistributionResponse), args.Error(1)
}

func (m *MockDashboardRepository) GetTopMovingSKUs(ctx context.Context, companyID uuid.UUID, days int, limit int) ([]TopMovingSKUResponse, error) {
	args := m.Called(ctx, companyID, days, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]TopMovingSKUResponse), args.Error(1)
}

func TestNewDashboardService(t *testing.T) {
	mockRepo := new(MockDashboardRepository)
	service := NewDashboardService(mockRepo)
	assert.NotNil(t, service)
}

func TestDashboardService_GetOverview(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		setupMock     func(*MockDashboardRepository)
		expectedError string
	}{
		{
			name:      "success get overview",
			companyID: companyID,
			setupMock: func(m *MockDashboardRepository) {
				response := &DashboardOverviewResponse{
					TotalSKUs:        10,
					TotalFacilities:  5,
					TotalStockValue:  1000.0,
					LowStockCount:    2,
				}
				m.On("GetOverview", mock.Anything, companyID).Return(response, nil)
			},
			expectedError: "",
		},
		{
			name:      "error from repository",
			companyID: companyID,
			setupMock: func(m *MockDashboardRepository) {
				m.On("GetOverview", mock.Anything, companyID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetOverview(context.Background(), tt.companyID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, int64(10), result.TotalSKUs)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDashboardService_GetStockMovement(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		days          int
		setupMock     func(*MockDashboardRepository)
		expectedError string
		expectedDays  int
	}{
		{
			name:      "success get stock movement",
			companyID: companyID,
			days:      7,
			setupMock: func(m *MockDashboardRepository) {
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
			expectedError: "",
			expectedDays:  7,
		},
		{
			name:      "days less than 1 defaults to 7",
			companyID: companyID,
			days:      0,
			setupMock: func(m *MockDashboardRepository) {
				response := []StockMovementResponse{}
				m.On("GetStockMovement", mock.Anything, companyID, 7).Return(response, nil)
			},
			expectedError: "",
			expectedDays:  7,
		},
		{
			name:      "days greater than 90 defaults to 90",
			companyID: companyID,
			days:      100,
			setupMock: func(m *MockDashboardRepository) {
				response := []StockMovementResponse{}
				m.On("GetStockMovement", mock.Anything, companyID, 90).Return(response, nil)
			},
			expectedError: "",
			expectedDays:  90,
		},
		{
			name:      "error from repository",
			companyID: companyID,
			days:      7,
			setupMock: func(m *MockDashboardRepository) {
				m.On("GetStockMovement", mock.Anything, companyID, 7).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedDays:  7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetStockMovement(context.Background(), tt.companyID, tt.days)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDashboardService_GetTopInboundProducts(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		limit         int
		setupMock     func(*MockDashboardRepository)
		expectedError string
		expectedLimit int
	}{
		{
			name:      "success get top inbound products",
			companyID: companyID,
			limit:     10,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopProductResponse{
					{
						SKUID:    uuid.New().String(),
						SKUCode:  "SKU001",
						SKUName:  "Product 1",
						TotalQty: 100.0,
					},
				}
				m.On("GetTopProducts", mock.Anything, companyID, "IN", 10).Return(response, nil)
			},
			expectedError: "",
			expectedLimit: 10,
		},
		{
			name:      "limit less than 1 defaults to 10",
			companyID: companyID,
			limit:     0,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopProductResponse{}
				m.On("GetTopProducts", mock.Anything, companyID, "IN", 10).Return(response, nil)
			},
			expectedError: "",
			expectedLimit: 10,
		},
		{
			name:      "limit greater than 50 defaults to 50",
			companyID: companyID,
			limit:     100,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopProductResponse{}
				m.On("GetTopProducts", mock.Anything, companyID, "IN", 50).Return(response, nil)
			},
			expectedError: "",
			expectedLimit: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetTopInboundProducts(context.Background(), tt.companyID, tt.limit)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDashboardService_GetTopOutboundProducts(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		limit         int
		setupMock     func(*MockDashboardRepository)
		expectedError string
		expectedLimit int
	}{
		{
			name:      "success get top outbound products",
			companyID: companyID,
			limit:     10,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopProductResponse{
					{
						SKUID:    uuid.New().String(),
						SKUCode:  "SKU001",
						SKUName:  "Product 1",
						TotalQty: 50.0,
					},
				}
				m.On("GetTopProducts", mock.Anything, companyID, "OUT", 10).Return(response, nil)
			},
			expectedError: "",
			expectedLimit: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetTopOutboundProducts(context.Background(), tt.companyID, tt.limit)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDashboardService_GetFacilityStock(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		setupMock     func(*MockDashboardRepository)
		expectedError string
	}{
		{
			name:      "success get facility stock",
			companyID: companyID,
			setupMock: func(m *MockDashboardRepository) {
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
			expectedError: "",
		},
		{
			name:      "error from repository",
			companyID: companyID,
			setupMock: func(m *MockDashboardRepository) {
				m.On("GetFacilityStock", mock.Anything, companyID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

		for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetFacilityStock(context.Background(), tt.companyID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDashboardService_GetStockDistribution(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		setupMock     func(*MockDashboardRepository)
		expectedError string
	}{
		{
			name:      "success get stock distribution",
			companyID: companyID,
			setupMock: func(m *MockDashboardRepository) {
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
			expectedError: "",
		},
		{
			name:      "error from repository",
			companyID: companyID,
			setupMock: func(m *MockDashboardRepository) {
				m.On("GetStockDistribution", mock.Anything, companyID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetStockDistribution(context.Background(), tt.companyID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDashboardService_GetTopMovingSKUs(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		days          int
		limit         int
		setupMock     func(*MockDashboardRepository)
		expectedError string
		expectedDays  int
		expectedLimit int
	}{
		{
			name:      "success get top moving SKUs",
			companyID: companyID,
			days:      30,
			limit:     10,
			setupMock: func(m *MockDashboardRepository) {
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
			expectedError: "",
			expectedDays:  30,
			expectedLimit: 10,
		},
		{
			name:      "days less than 1 defaults to 30",
			companyID: companyID,
			days:      0,
			limit:     10,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopMovingSKUResponse{}
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 30, 10).Return(response, nil)
			},
			expectedError: "",
			expectedDays:  30,
			expectedLimit: 10,
		},
		{
			name:      "days greater than 365 defaults to 365",
			companyID: companyID,
			days:      400,
			limit:     10,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopMovingSKUResponse{}
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 365, 10).Return(response, nil)
			},
			expectedError: "",
			expectedDays:  365,
			expectedLimit: 10,
		},
		{
			name:      "limit less than 1 defaults to 10",
			companyID: companyID,
			days:      30,
			limit:     0,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopMovingSKUResponse{}
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 30, 10).Return(response, nil)
			},
			expectedError: "",
			expectedDays:  30,
			expectedLimit: 10,
		},
		{
			name:      "limit greater than 50 defaults to 50",
			companyID: companyID,
			days:      30,
			limit:     100,
			setupMock: func(m *MockDashboardRepository) {
				response := []TopMovingSKUResponse{}
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 30, 50).Return(response, nil)
			},
			expectedError: "",
			expectedDays:  30,
			expectedLimit: 50,
		},
		{
			name:      "error from repository",
			companyID: companyID,
			days:      30,
			limit:     10,
			setupMock: func(m *MockDashboardRepository) {
				m.On("GetTopMovingSKUs", mock.Anything, companyID, 30, 10).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedDays:  30,
			expectedLimit: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockDashboardRepository)
			tt.setupMock(mockRepo)

			service := NewDashboardService(mockRepo)
			result, err := service.GetTopMovingSKUs(context.Background(), tt.companyID, tt.days, tt.limit)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

