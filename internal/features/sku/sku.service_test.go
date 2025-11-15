package sku

import (
	"StockManagementServer/internal/model"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockSKURepository is a mock implementation of SKURepository
type MockSKURepository struct {
	mock.Mock
}

func (m *MockSKURepository) Create(ctx context.Context, sku *model.SKU) error {
	args := m.Called(ctx, sku)
	return args.Error(0)
}

func (m *MockSKURepository) FindByID(ctx context.Context, id uuid.UUID) (*model.SKU, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.SKU), args.Error(1)
}

func (m *MockSKURepository) FindBySKUCode(ctx context.Context, skuCode string) (*model.SKU, error) {
	args := m.Called(ctx, skuCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.SKU), args.Error(1)
}

func (m *MockSKURepository) List(ctx context.Context, req *ListSKURequest) ([]model.SKU, int64, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]model.SKU), args.Get(1).(int64), args.Error(2)
}

func (m *MockSKURepository) Update(ctx context.Context, sku *model.SKU) error {
	args := m.Called(ctx, sku)
	return args.Error(0)
}

func (m *MockSKURepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSKURepository) HasStock(ctx context.Context, skuID uuid.UUID, companyID uuid.UUID) (bool, error) {
	args := m.Called(ctx, skuID, companyID)
	return args.Bool(0), args.Error(1)
}

func TestNewSKUService(t *testing.T) {
	mockRepo := new(MockSKURepository)
	service := NewSKUService(mockRepo)
	assert.NotNil(t, service)
}

func TestSKUService_List_EdgeCases(t *testing.T) {
	tests := []struct {
		name          string
		req           *ListSKURequest
		setupMock     func(*MockSKURepository)
		expectedError string
		validate      func(*testing.T, *ListSKUResponse)
	}{
		{
			name: "success list with Page < 1 - repository handles default",
			req: &ListSKURequest{
				Page:  0,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{
					{
						ID:      uuid.New(),
						SKUCode: "SKU001",
						Name:    "Test SKU",
						Status:  "active",
					},
				}
				// Repository will modify the request, so we accept any request
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(1), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 0, resp.Page) // Original request page
				assert.Equal(t, 10, resp.Limit)
			},
		},
		{
			name: "success list with Limit < 1 - repository handles default",
			req: &ListSKURequest{
				Page:  1,
				Limit: 0,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{
					{
						ID:      uuid.New(),
						SKUCode: "SKU001",
						Name:    "Test SKU",
						Status:  "active",
					},
				}
				// Repository will modify the request, so we accept any request
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(1), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 1, resp.Page)
				assert.Equal(t, 0, resp.Limit) // Original request limit
			},
		},
		{
			name: "success list with negative Page - repository handles default",
			req: &ListSKURequest{
				Page:  -1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{}
				// Repository will modify the request, so we accept any request
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(0), nil)
			},
			expectedError: "",
		},
		{
			name: "success list with negative Limit - repository handles default",
			req: &ListSKURequest{
				Page:  1,
				Limit: -5,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{}
				// Repository will modify the request, so we accept any request
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(0), nil)
			},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockSKURepository)
			tt.setupMock(mockRepo)

			service := NewSKUService(mockRepo)
			result, err := service.List(context.Background(), tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSKUService_Create(t *testing.T) {
	tests := []struct {
		name          string
		req           *CreateSKURequest
		setupMock     func(*MockSKURepository)
		expectedError string
	}{
		{
			name: "success create SKU",
			req: &CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKURepository) {
				m.On("FindBySKUCode", mock.Anything, "SKU001").Return(nil, nil)
				m.On("Create", mock.Anything, mock.MatchedBy(func(sku *model.SKU) bool {
					return sku.SKUCode == "SKU001" && sku.Name == "Test SKU" && sku.Status == "active"
				})).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "error SKU code already exists",
			req: &CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      uuid.New(),
					SKUCode: "SKU001",
					Name:    "Existing SKU",
				}
				m.On("FindBySKUCode", mock.Anything, "SKU001").Return(existingSKU, nil)
			},
			expectedError: "SKU code already exists",
		},
		{
			name: "error from FindBySKUCode repository",
			req: &CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKURepository) {
				m.On("FindBySKUCode", mock.Anything, "SKU001").Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name: "error from Create repository",
			req: &CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKURepository) {
				m.On("FindBySKUCode", mock.Anything, "SKU001").Return(nil, nil)
				m.On("Create", mock.Anything, mock.Anything).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name: "success create SKU with empty description",
			req: &CreateSKURequest{
				SKUCode:     "SKU002",
				Name:        "Test SKU",
				Description: "",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKURepository) {
				m.On("FindBySKUCode", mock.Anything, "SKU002").Return(nil, nil)
				m.On("Create", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockSKURepository)
			tt.setupMock(mockRepo)

			service := NewSKUService(mockRepo)
			result, err := service.Create(context.Background(), tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.SKUCode, result.SKUCode)
				assert.Equal(t, tt.req.Name, result.Name)
				assert.Equal(t, "active", result.Status)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSKUService_GetByID(t *testing.T) {
	skuID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockSKURepository)
		expectedError string
	}{
		{
			name: "success get SKU by ID",
			id:   skuID,
			setupMock: func(m *MockSKURepository) {
				sku := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(sku, nil)
			},
			expectedError: "",
		},
		{
			name: "error SKU not found",
			id:   skuID,
			setupMock: func(m *MockSKURepository) {
				m.On("FindByID", mock.Anything, skuID).Return(nil, nil)
			},
			expectedError: "SKU not found",
		},
		{
			name: "error from repository FindByID",
			id:   skuID,
			setupMock: func(m *MockSKURepository) {
				m.On("FindByID", mock.Anything, skuID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockSKURepository)
			tt.setupMock(mockRepo)

			service := NewSKUService(mockRepo)
			result, err := service.GetByID(context.Background(), tt.id)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, skuID, result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSKUService_List(t *testing.T) {
	tests := []struct {
		name          string
		req           *ListSKURequest
		setupMock     func(*MockSKURepository)
		expectedError string
		expectedTotal int64
		validate      func(*testing.T, *ListSKUResponse)
	}{
		{
			name: "success list SKUs",
			req: &ListSKURequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{
					{
						ID:      uuid.New(),
						SKUCode: "SKU001",
						Name:    "Test SKU 1",
						Status:  "active",
					},
					{
						ID:      uuid.New(),
						SKUCode: "SKU002",
						Name:    "Test SKU 2",
						Status:  "active",
					},
				}
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(2), nil)
			},
			expectedError: "",
			expectedTotal: 2,
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 1, resp.Page)
				assert.Equal(t, 10, resp.Limit)
				assert.Equal(t, 1, resp.TotalPages)
			},
		},
		{
			name: "success list with search",
			req: &ListSKURequest{
				Search: "SKU001",
				Page:   1,
				Limit:  10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{
					{
						ID:      uuid.New(),
						SKUCode: "SKU001",
						Name:    "Test SKU 1",
						Status:  "active",
					},
				}
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(1), nil)
			},
			expectedError: "",
			expectedTotal: 1,
		},
		{
			name: "error from repository List",
			req: &ListSKURequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				m.On("List", mock.Anything, mock.Anything).Return(nil, int64(0), assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedTotal: 0,
		},
		{
			name: "success list with pagination edge case - exact division",
			req: &ListSKURequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := make([]model.SKU, 10)
				for i := range skus {
					skus[i] = model.SKU{
						ID:      uuid.New(),
						SKUCode: "SKU" + string(rune(i)),
						Name:    "Test SKU",
						Status:  "active",
					}
				}
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(20), nil)
			},
			expectedError: "",
			expectedTotal: 20,
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 2, resp.TotalPages) // 20 / 10 = 2
			},
		},
		{
			name: "success list with pagination edge case - remainder",
			req: &ListSKURequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := make([]model.SKU, 5)
				for i := range skus {
					skus[i] = model.SKU{
						ID:      uuid.New(),
						SKUCode: "SKU" + string(rune(i)),
						Name:    "Test SKU",
						Status:  "active",
					}
				}
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(25), nil)
			},
			expectedError: "",
			expectedTotal: 25,
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 3, resp.TotalPages) // 25 / 10 = 2.5, rounded up to 3
			},
		},
		{
			name: "success list with empty result",
			req: &ListSKURequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				m.On("List", mock.Anything, mock.Anything).Return([]model.SKU{}, int64(0), nil)
			},
			expectedError: "",
			expectedTotal: 0,
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 0, resp.TotalPages)
				assert.Equal(t, 0, len(resp.Data))
			},
		},
		{
			name: "success list with status filter",
			req: &ListSKURequest{
				Status: "active",
				Page:   1,
				Limit:  10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{
					{
						ID:      uuid.New(),
						SKUCode: "SKU001",
						Name:    "Test SKU",
						Status:  "active",
					},
				}
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(1), nil)
			},
			expectedError: "",
			expectedTotal: 1,
		},
		{
			name: "success list with pagination - single item remainder",
			req: &ListSKURequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockSKURepository) {
				skus := []model.SKU{
					{
						ID:      uuid.New(),
						SKUCode: "SKU001",
						Name:    "Test SKU",
						Status:  "active",
					},
				}
				m.On("List", mock.Anything, mock.Anything).Return(skus, int64(11), nil)
			},
			expectedError: "",
			expectedTotal: 11,
			validate: func(t *testing.T, resp *ListSKUResponse) {
				assert.Equal(t, 2, resp.TotalPages) // 11 / 10 = 1.1, rounded up to 2
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockSKURepository)
			tt.setupMock(mockRepo)

			service := NewSKUService(mockRepo)
			result, err := service.List(context.Background(), tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedTotal, result.Total)
				assert.Equal(t, tt.req.Page, result.Page)
				assert.Equal(t, tt.req.Limit, result.Limit)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSKUService_Update(t *testing.T) {
	skuID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		req           *UpdateSKURequest
		setupMock     func(*MockSKURepository)
		expectedError string
	}{
		{
			name: "success update SKU",
			id:   skuID,
			req: &UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "active",
			},
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Old Name",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("Update", mock.Anything, mock.MatchedBy(func(sku *model.SKU) bool {
					return sku.ID == skuID && sku.Name == "Updated SKU" && sku.Status == "active"
				})).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "error SKU not found",
			id:   skuID,
			req: &UpdateSKURequest{
				Name:   "Updated SKU",
				Status: "active",
			},
			setupMock: func(m *MockSKURepository) {
				m.On("FindByID", mock.Anything, skuID).Return(nil, nil)
			},
			expectedError: "SKU not found",
		},
		{
			name: "error from repository FindByID",
			id:   skuID,
			req: &UpdateSKURequest{
				Name:   "Updated SKU",
				Status: "active",
			},
			setupMock: func(m *MockSKURepository) {
				m.On("FindByID", mock.Anything, skuID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name: "error from repository Update",
			id:   skuID,
			req: &UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "active",
			},
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Old Name",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("Update", mock.Anything, mock.Anything).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name: "success update SKU to inactive",
			id:   skuID,
			req: &UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "inactive",
			},
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Old Name",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("Update", mock.Anything, mock.MatchedBy(func(sku *model.SKU) bool {
					return sku.Status == "inactive"
				})).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "success update SKU with empty description",
			id:   skuID,
			req: &UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "",
				Unit:        "box",
				Status:      "active",
			},
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Old Name",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("Update", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockSKURepository)
			tt.setupMock(mockRepo)

			service := NewSKUService(mockRepo)
			result, err := service.Update(context.Background(), tt.id, tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Name, result.Name)
				assert.Equal(t, tt.req.Status, result.Status)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSKUService_Delete(t *testing.T) {
	skuID := uuid.New()
	companyID := uuid.New()

	tests := []struct {
		name          string
		id            uuid.UUID
		companyID     uuid.UUID
		setupMock     func(*MockSKURepository)
		expectedError string
	}{
		{
			name:      "success delete SKU",
			id:        skuID,
			companyID: companyID,
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("HasStock", mock.Anything, skuID, companyID).Return(false, nil)
				m.On("Delete", mock.Anything, skuID).Return(nil)
			},
			expectedError: "",
		},
		{
			name:      "error SKU not found",
			id:        skuID,
			companyID: companyID,
			setupMock: func(m *MockSKURepository) {
				m.On("FindByID", mock.Anything, skuID).Return(nil, nil)
			},
			expectedError: "SKU not found",
		},
		{
			name:      "error cannot delete SKU with existing stock",
			id:        skuID,
			companyID: companyID,
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("HasStock", mock.Anything, skuID, companyID).Return(true, nil)
			},
			expectedError: "cannot delete SKU with existing stock",
		},
		{
			name:      "error from repository FindByID",
			id:        skuID,
			companyID: companyID,
			setupMock: func(m *MockSKURepository) {
				m.On("FindByID", mock.Anything, skuID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name:      "error from repository HasStock",
			id:        skuID,
			companyID: companyID,
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("HasStock", mock.Anything, skuID, companyID).Return(false, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name:      "error from repository Delete",
			id:        skuID,
			companyID: companyID,
			setupMock: func(m *MockSKURepository) {
				existingSKU := &model.SKU{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("FindByID", mock.Anything, skuID).Return(existingSKU, nil)
				m.On("HasStock", mock.Anything, skuID, companyID).Return(false, nil)
				m.On("Delete", mock.Anything, skuID).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockSKURepository)
			tt.setupMock(mockRepo)

			service := NewSKUService(mockRepo)
			err := service.Delete(context.Background(), tt.id, tt.companyID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
