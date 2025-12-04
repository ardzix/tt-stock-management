package stock

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/internal/features/vehicle"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockStockRepository is a mock implementation of StockRepository
type MockStockRepository struct {
	mock.Mock
}

func (m *MockStockRepository) CreateTransaction(ctx context.Context, tx *gorm.DB, st *model.StockTransaction, lines []model.StockTransactionLine) error {
	args := m.Called(ctx, tx, st, lines)
	return args.Error(0)
}

func (m *MockStockRepository) FindTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.StockTransaction, error) {
	args := m.Called(ctx, id, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.StockTransaction), args.Error(1)
}

func (m *MockStockRepository) FindByTrxNo(ctx context.Context, trxNo string, companyID uuid.UUID) (*model.StockTransaction, error) {
	args := m.Called(ctx, trxNo, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.StockTransaction), args.Error(1)
}

func (m *MockStockRepository) FindByIdempotencyKey(ctx context.Context, key string, companyID uuid.UUID) (*model.StockTransaction, error) {
	args := m.Called(ctx, key, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.StockTransaction), args.Error(1)
}

func (m *MockStockRepository) ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) ([]model.StockTransaction, int64, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]model.StockTransaction), args.Get(1).(int64), args.Error(2)
}

func (m *MockStockRepository) GetOrCreateBalance(ctx context.Context, tx *gorm.DB, companyID, facilityID, skuID uuid.UUID) (*model.StockBalance, error) {
	args := m.Called(ctx, tx, companyID, facilityID, skuID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.StockBalance), args.Error(1)
}

func (m *MockStockRepository) UpdateBalance(ctx context.Context, tx *gorm.DB, balance *model.StockBalance) error {
	args := m.Called(ctx, tx, balance)
	return args.Error(0)
}

func (m *MockStockRepository) ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) ([]OnHandStockResponse, int64, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]OnHandStockResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockStockRepository) BeginTx(ctx context.Context) *gorm.DB {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		// Return a mock gorm.DB that can be used for testing
		return &gorm.DB{}
	}
	return args.Get(0).(*gorm.DB)
}

// MockFacilitySKURepository is a mock implementation of FacilitySKURepository
type MockFacilitySKURepository struct {
	mock.Mock
}

func (m *MockFacilitySKURepository) Create(ctx context.Context, fs *model.FacilitySKU) error {
	args := m.Called(ctx, fs)
	return args.Error(0)
}

func (m *MockFacilitySKURepository) FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.FacilitySKU, error) {
	args := m.Called(ctx, id, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.FacilitySKU), args.Error(1)
}

func (m *MockFacilitySKURepository) FindByFacilityAndSKU(ctx context.Context, facilityID, skuID, companyID uuid.UUID) (*model.FacilitySKU, error) {
	args := m.Called(ctx, facilityID, skuID, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.FacilitySKU), args.Error(1)
}

func (m *MockFacilitySKURepository) ListByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]model.FacilitySKU, error) {
	args := m.Called(ctx, facilityID, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.FacilitySKU), args.Error(1)
}

func (m *MockFacilitySKURepository) Update(ctx context.Context, fs *model.FacilitySKU) error {
	args := m.Called(ctx, fs)
	return args.Error(0)
}

func (m *MockFacilitySKURepository) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	args := m.Called(ctx, id, companyID)
	return args.Error(0)
}

func (m *MockFacilitySKURepository) GetFacilityCompanyID(ctx context.Context, facilityID uuid.UUID) (uuid.UUID, error) {
	args := m.Called(ctx, facilityID)
	if args.Get(0) == nil {
		return uuid.Nil, args.Error(1)
	}
	return args.Get(0).(uuid.UUID), args.Error(1)
}

// MockVehicleRepository is a mock implementation of VehicleRepository
type MockVehicleRepository struct {
	mock.Mock
}

func (m *MockVehicleRepository) Create(ctx context.Context, vehicle *model.Vehicle) error {
	args := m.Called(ctx, vehicle)
	return args.Error(0)
}

func (m *MockVehicleRepository) FindByID(ctx context.Context, id, companyID uuid.UUID) (*model.Vehicle, error) {
	args := m.Called(ctx, id, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Vehicle), args.Error(1)
}

func (m *MockVehicleRepository) FindByVehicleID(ctx context.Context, vehicleID string, companyID uuid.UUID) (*model.Vehicle, error) {
	args := m.Called(ctx, vehicleID, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Vehicle), args.Error(1)
}

func (m *MockVehicleRepository) FindByLicensePlate(ctx context.Context, licensePlate string, companyID uuid.UUID) (*model.Vehicle, error) {
	args := m.Called(ctx, licensePlate, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Vehicle), args.Error(1)
}

func (m *MockVehicleRepository) FindByFacility(ctx context.Context, facilityID, companyID uuid.UUID) ([]*model.Vehicle, error) {
	args := m.Called(ctx, facilityID, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Vehicle), args.Error(1)
}

func (m *MockVehicleRepository) List(ctx context.Context, req *vehicle.ListVehicleRequest, companyID uuid.UUID) ([]*model.Vehicle, int64, error) {
	args := m.Called(ctx, req, companyID)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.Vehicle), args.Get(1).(int64), args.Error(2)
}

func (m *MockVehicleRepository) Update(ctx context.Context, vehicle *model.Vehicle) error {
	args := m.Called(ctx, vehicle)
	return args.Error(0)
}

func (m *MockVehicleRepository) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	args := m.Called(ctx, id, companyID)
	return args.Error(0)
}

func (m *MockVehicleRepository) BeginTx(ctx context.Context) *gorm.DB {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return &gorm.DB{}
	}
	return args.Get(0).(*gorm.DB)
}

func TestNewStockService(t *testing.T) {
	mockRepo := new(MockStockRepository)
	mockFacilitySKURepo := new(MockFacilitySKURepository)
	mockVehicleRepo := new(MockVehicleRepository)
	service := NewStockService(mockRepo, mockFacilitySKURepo, mockVehicleRepo)
	assert.NotNil(t, service)
}

func TestStockService_GetTransactionByID(t *testing.T) {
	trxID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		companyID     uuid.UUID
		setupMock     func(*MockStockRepository)
		expectedError string
	}{
		{
			name:      "success get transaction by ID",
			id:        trxID,
			companyID: companyID,
			setupMock: func(m *MockStockRepository) {
				trx := &model.StockTransaction{
					ID:       trxID,
					CompanyID: companyID,
					TrxNo:    "IN-20240101-12345",
					TrxType:  model.TrxTypeIn,
					TrxDate:  time.Now(),
				}
				m.On("FindTransactionByID", mock.Anything, trxID, companyID).Return(trx, nil)
			},
			expectedError: "",
		},
		{
			name:      "error transaction not found",
			id:        trxID,
			companyID: companyID,
			setupMock: func(m *MockStockRepository) {
				m.On("FindTransactionByID", mock.Anything, trxID, companyID).Return(nil, nil)
			},
			expectedError: "transaction not found",
		},
		{
			name:      "error from repository",
			id:        trxID,
			companyID: companyID,
			setupMock: func(m *MockStockRepository) {
				m.On("FindTransactionByID", mock.Anything, trxID, companyID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockStockRepository)
			mockFacilitySKURepo := new(MockFacilitySKURepository)
			tt.setupMock(mockRepo)

			mockVehicleRepo := new(MockVehicleRepository)
			service := NewStockService(mockRepo, mockFacilitySKURepo, mockVehicleRepo)
			result, err := service.GetTransactionByID(context.Background(), tt.id, tt.companyID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, trxID, result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestStockService_ListTransactions(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		req           *ListStockTransactionRequest
		setupMock     func(*MockStockRepository)
		expectedError string
		expectedTotal int64
		expectedIn    float64
		expectedOut   float64
	}{
		{
			name:      "success list transactions",
			companyID: companyID,
			req: &ListStockTransactionRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockStockRepository) {
				transactions := []model.StockTransaction{
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						TrxNo:     "IN-20240101-12345",
						TrxType:   model.TrxTypeIn,
						TrxDate:   time.Now(),
						Lines: []model.StockTransactionLine{
							{Qty: 100},
						},
					},
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						TrxNo:     "OUT-20240101-12346",
						TrxType:   model.TrxTypeOut,
						TrxDate:   time.Now(),
						Lines: []model.StockTransactionLine{
							{Qty: 40},
						},
					},
				}
				m.On("ListTransactions", mock.Anything, companyID, mock.Anything).Return(transactions, int64(2), nil)
			},
			expectedError: "",
			expectedTotal: 2,
			expectedIn:    100,
			expectedOut:   40,
		},
		{
			name:      "error from repository",
			companyID: companyID,
			req: &ListStockTransactionRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockStockRepository) {
				m.On("ListTransactions", mock.Anything, companyID, mock.Anything).Return(nil, int64(0), assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedTotal: 0,
			expectedIn:    0,
			expectedOut:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockStockRepository)
			mockFacilitySKURepo := new(MockFacilitySKURepository)
			tt.setupMock(mockRepo)

			mockVehicleRepo := new(MockVehicleRepository)
			service := NewStockService(mockRepo, mockFacilitySKURepo, mockVehicleRepo)
			result, err := service.ListTransactions(context.Background(), tt.companyID, tt.req)

				if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedTotal, result.Total)
					assert.InDelta(t, tt.expectedIn, result.TotalIn, 0.0001)
					assert.InDelta(t, tt.expectedOut, result.TotalOut, 0.0001)
					assert.InDelta(t, tt.expectedIn-tt.expectedOut, result.TotalInHandStock, 0.0001)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestStockService_ListOnHandStock(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		req           *OnHandStockRequest
		setupMock     func(*MockStockRepository)
		expectedError string
		expectedTotal int64
	}{
		{
			name:      "success list on hand stock",
			companyID: companyID,
			req: &OnHandStockRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockStockRepository) {
				results := []OnHandStockResponse{
					{
						FacilityID: uuid.New(),
						SKUID:      uuid.New(),
						OnHandQty:  100.0,
					},
				}
				m.On("ListOnHandStock", mock.Anything, companyID, mock.Anything).Return(results, int64(1), nil)
			},
			expectedError: "",
			expectedTotal: 1,
		},
		{
			name:      "error from repository",
			companyID: companyID,
			req: &OnHandStockRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockStockRepository) {
				m.On("ListOnHandStock", mock.Anything, companyID, mock.Anything).Return(nil, int64(0), assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedTotal: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockStockRepository)
			mockFacilitySKURepo := new(MockFacilitySKURepository)
			tt.setupMock(mockRepo)

			mockVehicleRepo := new(MockVehicleRepository)
			service := NewStockService(mockRepo, mockFacilitySKURepo, mockVehicleRepo)
			result, err := service.ListOnHandStock(context.Background(), tt.companyID, tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedTotal, result.Total)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

