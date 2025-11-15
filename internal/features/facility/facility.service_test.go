package facility

import (
	"StockManagementServer/internal/model"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockFacilityRepository is a mock implementation of FacilityRepository
type MockFacilityRepository struct {
	mock.Mock
}

func (m *MockFacilityRepository) Create(ctx context.Context, facility *model.Facility) error {
	args := m.Called(ctx, facility)
	return args.Error(0)
}

func (m *MockFacilityRepository) FindByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*model.Facility, error) {
	args := m.Called(ctx, id, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Facility), args.Error(1)
}

func (m *MockFacilityRepository) FindByCode(ctx context.Context, code string, companyID uuid.UUID) (*model.Facility, error) {
	args := m.Called(ctx, code, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Facility), args.Error(1)
}

func (m *MockFacilityRepository) List(ctx context.Context, companyID uuid.UUID, req *ListFacilityRequest) ([]model.Facility, int64, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]model.Facility), args.Get(1).(int64), args.Error(2)
}

func (m *MockFacilityRepository) Update(ctx context.Context, facility *model.Facility) error {
	args := m.Called(ctx, facility)
	return args.Error(0)
}

func (m *MockFacilityRepository) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	args := m.Called(ctx, id, companyID)
	return args.Error(0)
}

func (m *MockFacilityRepository) HasStock(ctx context.Context, facilityID uuid.UUID, companyID uuid.UUID) (bool, error) {
	args := m.Called(ctx, facilityID, companyID)
	return args.Bool(0), args.Error(1)
}

func TestNewFacilityService(t *testing.T) {
	mockRepo := new(MockFacilityRepository)
	service := NewFacilityService(mockRepo)
	assert.NotNil(t, service)
}

func TestFacilityService_Create(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		req           *CreateFacilityRequest
		setupMock     func(*MockFacilityRepository)
		expectedError string
	}{
		{
			name:      "success create facility",
			companyID: companyID,
			req: &CreateFacilityRequest{
				Code:    "WH001",
				Name:    "Warehouse 1",
				Address: "Jakarta",
			},
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByCode", mock.Anything, "WH001", companyID).Return(nil, nil)
				m.On("Create", mock.Anything, mock.MatchedBy(func(f *model.Facility) bool {
					return f.Code == "WH001" && f.Name == "Warehouse 1" && f.Status == "active"
				})).Return(nil)
			},
			expectedError: "",
		},
		{
			name:      "error facility code already exists",
			companyID: companyID,
			req: &CreateFacilityRequest{
				Code:    "WH001",
				Name:    "Warehouse 1",
				Address: "Jakarta",
			},
			setupMock: func(m *MockFacilityRepository) {
				existing := &model.Facility{
					ID:        uuid.New(),
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Existing Warehouse",
				}
				m.On("FindByCode", mock.Anything, "WH001", companyID).Return(existing, nil)
			},
			expectedError: "facility code already exists in your company",
		},
		{
			name:      "error from FindByCode repository",
			companyID: companyID,
			req: &CreateFacilityRequest{
				Code:    "WH001",
				Name:    "Warehouse 1",
				Address: "Jakarta",
			},
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByCode", mock.Anything, "WH001", companyID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name:      "error from Create repository",
			companyID: companyID,
			req: &CreateFacilityRequest{
				Code:    "WH001",
				Name:    "Warehouse 1",
				Address: "Jakarta",
			},
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByCode", mock.Anything, "WH001", companyID).Return(nil, nil)
				m.On("Create", mock.Anything, mock.Anything).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockFacilityRepository)
			tt.setupMock(mockRepo)

			service := NewFacilityService(mockRepo)
			result, err := service.Create(context.Background(), tt.companyID, tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Code, result.Code)
				assert.Equal(t, tt.req.Name, result.Name)
				assert.Equal(t, "active", result.Status)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestFacilityService_GetByID(t *testing.T) {
	facilityID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		companyID     uuid.UUID
		setupMock     func(*MockFacilityRepository)
		expectedError string
	}{
		{
			name:      "success get facility by ID",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				facility := &model.Facility{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Warehouse 1",
					Status:    "active",
				}
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(facility, nil)
			},
			expectedError: "",
		},
		{
			name:      "error facility not found",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(nil, nil)
			},
			expectedError: "facility not found",
		},
		{
			name:      "error from repository FindByID",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockFacilityRepository)
			tt.setupMock(mockRepo)

			service := NewFacilityService(mockRepo)
			result, err := service.GetByID(context.Background(), tt.id, tt.companyID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, facilityID, result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestFacilityService_List(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		req           *ListFacilityRequest
		setupMock     func(*MockFacilityRepository)
		expectedError string
		expectedTotal int64
	}{
		{
			name:      "success list facilities",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockFacilityRepository) {
				facilities := []model.Facility{
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						Code:      "WH001",
						Name:      "Warehouse 1",
						Status:    "active",
					},
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						Code:      "WH002",
						Name:      "Warehouse 2",
						Status:    "active",
					},
				}
				m.On("List", mock.Anything, companyID, mock.Anything).Return(facilities, int64(2), nil)
			},
			expectedError: "",
			expectedTotal: 2,
		},
		{
			name:      "error from repository List",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockFacilityRepository) {
				m.On("List", mock.Anything, companyID, mock.Anything).Return(nil, int64(0), assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedTotal: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockFacilityRepository)
			tt.setupMock(mockRepo)

			service := NewFacilityService(mockRepo)
			result, err := service.List(context.Background(), tt.companyID, tt.req)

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

func TestFacilityService_List_EdgeCases(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		companyID     uuid.UUID
		req           *ListFacilityRequest
		setupMock     func(*MockFacilityRepository)
		expectedError string
		validate      func(*testing.T, *ListFacilityResponse)
	}{
		{
			name:      "success list with Page < 1 - repository handles default",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  0,
				Limit: 10,
			},
			setupMock: func(m *MockFacilityRepository) {
				facilities := []model.Facility{
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						Code:      "WH001",
						Name:      "Warehouse 1",
						Status:    "active",
					},
				}
				m.On("List", mock.Anything, companyID, mock.Anything).Return(facilities, int64(1), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListFacilityResponse) {
				assert.Equal(t, 0, resp.Page) // Original request page
				assert.Equal(t, 10, resp.Limit)
			},
		},
		{
			name:      "success list with Limit < 1 - repository handles default",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  1,
				Limit: 0,
			},
			setupMock: func(m *MockFacilityRepository) {
				facilities := []model.Facility{
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						Code:      "WH001",
						Name:      "Warehouse 1",
						Status:    "active",
					},
				}
				m.On("List", mock.Anything, companyID, mock.Anything).Return(facilities, int64(1), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListFacilityResponse) {
				assert.Equal(t, 1, resp.Page)
				assert.Equal(t, 0, resp.Limit) // Original request limit
			},
		},
		{
			name:      "success list with empty result",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockFacilityRepository) {
				m.On("List", mock.Anything, companyID, mock.Anything).Return([]model.Facility{}, int64(0), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListFacilityResponse) {
				assert.Equal(t, 0, resp.TotalPages)
				assert.Equal(t, 0, len(resp.Data))
			},
		},
		{
			name:      "success list with pagination edge case - exact division",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockFacilityRepository) {
				facilities := make([]model.Facility, 10)
				for i := range facilities {
					facilities[i] = model.Facility{
						ID:        uuid.New(),
						CompanyID: companyID,
						Code:      "WH" + string(rune(i)),
						Name:      "Warehouse",
						Status:    "active",
					}
				}
				m.On("List", mock.Anything, companyID, mock.Anything).Return(facilities, int64(20), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListFacilityResponse) {
				assert.Equal(t, 2, resp.TotalPages) // 20 / 10 = 2
			},
		},
		{
			name:      "success list with pagination edge case - remainder",
			companyID: companyID,
			req: &ListFacilityRequest{
				Page:  1,
				Limit: 10,
			},
			setupMock: func(m *MockFacilityRepository) {
				facilities := make([]model.Facility, 5)
				for i := range facilities {
					facilities[i] = model.Facility{
						ID:        uuid.New(),
						CompanyID: companyID,
						Code:      "WH" + string(rune(i)),
						Name:      "Warehouse",
						Status:    "active",
					}
				}
				m.On("List", mock.Anything, companyID, mock.Anything).Return(facilities, int64(25), nil)
			},
			expectedError: "",
			validate: func(t *testing.T, resp *ListFacilityResponse) {
				assert.Equal(t, 3, resp.TotalPages) // 25 / 10 = 2.5, rounded up to 3
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockFacilityRepository)
			tt.setupMock(mockRepo)

			service := NewFacilityService(mockRepo)
			result, err := service.List(context.Background(), tt.companyID, tt.req)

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

func TestFacilityService_Update(t *testing.T) {
	facilityID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		companyID     uuid.UUID
		req           *UpdateFacilityRequest
		setupMock     func(*MockFacilityRepository)
		expectedError string
	}{
		{
			name:      "success update facility",
			id:        facilityID,
			companyID: companyID,
			req: &UpdateFacilityRequest{
				Name:    "Updated Warehouse",
				Address: "Updated Address",
				Status:  "active",
			},
			setupMock: func(m *MockFacilityRepository) {
				existing := &model.Facility{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Old Name",
					Status:    "active",
				}
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(existing, nil)
				m.On("Update", mock.Anything, mock.MatchedBy(func(f *model.Facility) bool {
					return f.ID == facilityID && f.Name == "Updated Warehouse"
				})).Return(nil)
			},
			expectedError: "",
		},
		{
			name:      "error facility not found",
			id:        facilityID,
			companyID: companyID,
			req: &UpdateFacilityRequest{
				Name:   "Updated Warehouse",
				Status: "active",
			},
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(nil, nil)
			},
			expectedError: "facility not found",
		},
		{
			name:      "error from repository Update",
			id:        facilityID,
			companyID: companyID,
			req: &UpdateFacilityRequest{
				Name:    "Updated Warehouse",
				Address: "Updated Address",
				Status:  "active",
			},
			setupMock: func(m *MockFacilityRepository) {
				existing := &model.Facility{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Old Name",
					Status:    "active",
				}
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(existing, nil)
				m.On("Update", mock.Anything, mock.Anything).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockFacilityRepository)
			tt.setupMock(mockRepo)

			service := NewFacilityService(mockRepo)
			result, err := service.Update(context.Background(), tt.id, tt.companyID, tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Name, result.Name)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestFacilityService_Delete(t *testing.T) {
	facilityID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		companyID     uuid.UUID
		setupMock     func(*MockFacilityRepository)
		expectedError string
	}{
		{
			name:      "success delete facility",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				existing := &model.Facility{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Warehouse 1",
					Status:    "active",
				}
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(existing, nil)
				m.On("HasStock", mock.Anything, facilityID, companyID).Return(false, nil)
				m.On("Delete", mock.Anything, facilityID, companyID).Return(nil)
			},
			expectedError: "",
		},
		{
			name:      "error facility not found",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(nil, nil)
			},
			expectedError: "facility not found",
		},
		{
			name:      "error cannot delete facility with existing stock",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				existing := &model.Facility{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Warehouse 1",
					Status:    "active",
				}
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(existing, nil)
				m.On("HasStock", mock.Anything, facilityID, companyID).Return(true, nil)
			},
			expectedError: "cannot delete facility with existing stock",
		},
		{
			name:      "error from repository HasStock",
			id:        facilityID,
			companyID: companyID,
			setupMock: func(m *MockFacilityRepository) {
				existing := &model.Facility{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Warehouse 1",
					Status:    "active",
				}
				m.On("FindByID", mock.Anything, facilityID, companyID).Return(existing, nil)
				m.On("HasStock", mock.Anything, facilityID, companyID).Return(false, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockFacilityRepository)
			tt.setupMock(mockRepo)

			service := NewFacilityService(mockRepo)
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

