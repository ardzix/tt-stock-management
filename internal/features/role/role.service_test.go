package role

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"testing"
	"time"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRoleRepository is a mock implementation of IRepository
type MockRoleRepository struct {
	mock.Mock
}

func (m *MockRoleRepository) GetPaginated(req *dt.Request) (dt.PaginatedResponse[model.Role], error) {
	args := m.Called(req)
	return args.Get(0).(dt.PaginatedResponse[model.Role]), args.Error(1)
}

func (m *MockRoleRepository) FindById(id uuid.UUID, role *model.Role) error {
	args := m.Called(id, role)
	if args.Get(0) != nil {
		*role = *args.Get(0).(*model.Role)
	}
	return args.Error(1)
}

func (m *MockRoleRepository) FindByNameAndCompany(name string, companyID uuid.UUID, role *model.Role) error {
	args := m.Called(name, companyID, role)
	if args.Get(0) != nil {
		*role = *args.Get(0).(*model.Role)
	}
	return args.Error(1)
}

func (m *MockRoleRepository) Create(role *model.Role) error {
	args := m.Called(role)
	if args.Get(0) != nil {
		*role = *args.Get(0).(*model.Role)
	}
	return args.Error(1)
}

func (m *MockRoleRepository) Update(id uuid.UUID, role *model.Role) error {
	args := m.Called(id, role)
	if args.Get(0) != nil {
		*role = *args.Get(0).(*model.Role)
	}
	return args.Error(1)
}

func (m *MockRoleRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestRoleService_Show(t *testing.T) {
	roleID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockRoleRepository)
		expectedError string
	}{
		{
			name: "success get role by ID",
			id:   roleID,
			setupMock: func(m *MockRoleRepository) {
				role := &model.Role{
					ID:        roleID,
					Name:      "Admin",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("FindById", roleID, mock.AnythingOfType("*model.Role")).Return(role, nil).Run(func(args mock.Arguments) {
					rolePtr := args.Get(1).(*model.Role)
					*rolePtr = *role
				})
			},
			expectedError: "",
		},
		{
			name: "error from repository",
			id:   roleID,
			setupMock: func(m *MockRoleRepository) {
				m.On("FindById", roleID, mock.AnythingOfType("*model.Role")).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoleRepository)
			tt.setupMock(mockRepo)

			service := &RoleService{
				repository: mockRepo,
			}
			result, err := service.Show(tt.id)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, roleID.String(), result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRoleService_Delete(t *testing.T) {
	roleID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockRoleRepository)
		expectedError string
	}{
		{
			name: "success delete role",
			id:   roleID,
			setupMock: func(m *MockRoleRepository) {
				m.On("Delete", roleID).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "error role not found",
			id:   roleID,
			setupMock: func(m *MockRoleRepository) {
				m.On("Delete", roleID).Return(assert.AnError)
			},
			expectedError: "role not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoleRepository)
			tt.setupMock(mockRepo)

			service := &RoleService{
				repository: mockRepo,
			}
			err := service.Delete(tt.id)

			if tt.expectedError != "" {
				assert.Error(t, err)
				customErr, ok := err.(*helper.CustomError)
				if ok {
					assert.Equal(t, 404, customErr.Code)
				}
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}


func TestRoleService_Index(t *testing.T) {
	tests := []struct {
		name          string
		req           *helper.PaginationRequest
		setupMock     func(*MockRoleRepository)
		expectedError string
	}{
		{
			name: "success list roles",
			req: &helper.PaginationRequest{
				Page:     1,
				PageSize: 10,
			},
			setupMock: func(m *MockRoleRepository) {
				paginated := dt.PaginatedResponse[model.Role]{
					Records: []model.Role{
						{
							ID:        uuid.New(),
							Name:      "Admin",
							CreatedAt: time.Now(),
							UpdatedAt: time.Now(),
						},
					},
					TotalCount: 1,
					TotalPages: 1,
					Page:       1,
					PageSize:   10,
				}
				m.On("GetPaginated", mock.AnythingOfType("*dt.Request")).Return(paginated, nil)
			},
			expectedError: "",
		},
		{
			name: "error from repository",
			req: &helper.PaginationRequest{
				Page:     1,
				PageSize: 10,
			},
			setupMock: func(m *MockRoleRepository) {
				m.On("GetPaginated", mock.AnythingOfType("*dt.Request")).Return(dt.PaginatedResponse[model.Role]{}, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoleRepository)
			tt.setupMock(mockRepo)

			service := &RoleService{
				repository: mockRepo,
			}
			result, err := service.Index(tt.req)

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

func TestRoleService_Store(t *testing.T) {
	tests := []struct {
		name          string
		req           *RoleRequest
		setupMock     func(*MockRoleRepository)
		expectedError string
	}{
		{
			name: "success create role",
			req: &RoleRequest{
				Name: "New Role",
			},
			setupMock: func(m *MockRoleRepository) {
				newRole := &model.Role{
					ID:        uuid.New(),
					Name:      "New Role",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("Create", mock.AnythingOfType("*model.Role")).Return(newRole, nil).Run(func(args mock.Arguments) {
					rolePtr := args.Get(0).(*model.Role)
					rolePtr.ID = newRole.ID
					rolePtr.CreatedAt = newRole.CreatedAt
					rolePtr.UpdatedAt = newRole.UpdatedAt
				})
			},
			expectedError: "",
		},
		{
			name: "error from repository",
			req: &RoleRequest{
				Name: "New Role",
			},
			setupMock: func(m *MockRoleRepository) {
				m.On("Create", mock.AnythingOfType("*model.Role")).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoleRepository)
			tt.setupMock(mockRepo)

			service := &RoleService{
				repository: mockRepo,
			}
			result, err := service.Store(tt.req)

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

func TestRoleService_Update(t *testing.T) {
	roleID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		req           *RoleRequest
		setupMock     func(*MockRoleRepository)
		expectedError string
	}{
		{
			name: "success update role",
			id:   roleID,
			req: &RoleRequest{
				Name: "Updated Role",
			},
			setupMock: func(m *MockRoleRepository) {
				existingRole := &model.Role{
					ID:        roleID,
					Name:      "Old Role",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("FindById", roleID, mock.AnythingOfType("*model.Role")).Return(existingRole, nil).Run(func(args mock.Arguments) {
					rolePtr := args.Get(1).(*model.Role)
					*rolePtr = *existingRole
				})
				updatedRole := &model.Role{
					ID:        roleID,
					Name:      "Updated Role",
					CreatedAt: existingRole.CreatedAt,
					UpdatedAt: time.Now(),
				}
				m.On("Update", roleID, mock.AnythingOfType("*model.Role")).Return(updatedRole, nil).Run(func(args mock.Arguments) {
					rolePtr := args.Get(1).(*model.Role)
					*rolePtr = *updatedRole
				})
			},
			expectedError: "",
		},
		{
			name: "error role not found",
			id:   roleID,
			req: &RoleRequest{
				Name: "Updated Role",
			},
			setupMock: func(m *MockRoleRepository) {
				m.On("FindById", roleID, mock.AnythingOfType("*model.Role")).Return(nil, assert.AnError)
			},
			expectedError: "role not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoleRepository)
			tt.setupMock(mockRepo)

			service := &RoleService{
				repository: mockRepo,
			}
			result, err := service.Update(tt.id, tt.req)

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
