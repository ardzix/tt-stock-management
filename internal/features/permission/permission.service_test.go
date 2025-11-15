package permission

import (
	"StockManagementServer/internal/model"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockPermissionRepository is a mock implementation of IRepository
type MockPermissionRepository struct {
	mock.Mock
}

func (m *MockPermissionRepository) FindAll() ([]model.Permission, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Permission), args.Error(1)
}

func (m *MockPermissionRepository) Create(permissions []*model.RolePermission) error {
	args := m.Called(permissions)
	return args.Error(0)
}

func (m *MockPermissionRepository) Delete(roleID uuid.UUID) error {
	args := m.Called(roleID)
	return args.Error(0)
}

func TestPermissionService_GetGroupedPermissions(t *testing.T) {
	tests := []struct {
		name          string
		setupMock     func(*MockPermissionRepository)
		expectedError string
		expectedCount int
	}{
		{
			name: "success get grouped permissions",
			setupMock: func(m *MockPermissionRepository) {
				permissions := []model.Permission{
					{
						ID:    uuid.New(),
						Name:  "Create User",
						Key:   "user.create",
						Group: "User",
					},
					{
						ID:    uuid.New(),
						Name:  "Update User",
						Key:   "user.update",
						Group: "User",
					},
					{
						ID:    uuid.New(),
						Name:  "Create Role",
						Key:   "role.create",
						Group: "Role",
					},
				}
				m.On("FindAll").Return(permissions, nil)
			},
			expectedError: "",
			expectedCount: 2, // 2 groups: User and Role
		},
		{
			name: "error from repository",
			setupMock: func(m *MockPermissionRepository) {
				m.On("FindAll").Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
			expectedCount: 0,
		},
		{
			name: "success with empty permissions",
			setupMock: func(m *MockPermissionRepository) {
				m.On("FindAll").Return([]model.Permission{}, nil)
			},
			expectedError: "",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockPermissionRepository)
			tt.setupMock(mockRepo)

			service := &PermissionService{
				repository: mockRepo,
			}
			result, err := service.GetGroupedPermissions()

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				if result == nil && tt.expectedCount == 0 {
					// Empty permissions can return nil or empty slice
					// Both are acceptable
					return
				}
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedCount, len(result))
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestPermissionService_Store(t *testing.T) {
	roleID := uuid.New()
	permissionID1 := uuid.New()
	permissionID2 := uuid.New()
	tests := []struct {
		name          string
		req           *RolePermissionRequest
		setupMock     func(*MockPermissionRepository)
		expectedError string
	}{
		{
			name: "success store role permissions",
			req: &RolePermissionRequest{
				RoleID:        roleID,
				PermissionIDs: []uuid.UUID{permissionID1, permissionID2},
			},
			setupMock: func(m *MockPermissionRepository) {
				m.On("Delete", roleID).Return(nil)
				m.On("Create", mock.AnythingOfType("[]*model.RolePermission")).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "error from Delete repository",
			req: &RolePermissionRequest{
				RoleID:        roleID,
				PermissionIDs: []uuid.UUID{permissionID1},
			},
			setupMock: func(m *MockPermissionRepository) {
				m.On("Delete", roleID).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name: "error from Create repository",
			req: &RolePermissionRequest{
				RoleID:        roleID,
				PermissionIDs: []uuid.UUID{permissionID1},
			},
			setupMock: func(m *MockPermissionRepository) {
				m.On("Delete", roleID).Return(nil)
				m.On("Create", mock.AnythingOfType("[]*model.RolePermission")).Return(assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
		{
			name: "success with empty permission IDs",
			req: &RolePermissionRequest{
				RoleID:        roleID,
				PermissionIDs: []uuid.UUID{},
			},
			setupMock: func(m *MockPermissionRepository) {
				m.On("Delete", roleID).Return(nil)
				m.On("Create", mock.AnythingOfType("[]*model.RolePermission")).Return(nil)
			},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockPermissionRepository)
			tt.setupMock(mockRepo)

			service := &PermissionService{
				repository: mockRepo,
			}
			result, err := service.Store(tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				if len(tt.req.PermissionIDs) > 0 {
					assert.NotNil(t, result)
				}
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

