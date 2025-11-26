package user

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

// MockUserRepository is a mock implementation of IRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetPaginated(req *dt.Request) (dt.PaginatedResponse[model.User], error) {
	args := m.Called(req)
	return args.Get(0).(dt.PaginatedResponse[model.User]), args.Error(1)
}

func (m *MockUserRepository) FindById(userID uuid.UUID, user *model.User) error {
	args := m.Called(userID, user)
	if args.Get(0) != nil {
		*user = *args.Get(0).(*model.User)
	}
	return args.Error(1)
}

func (m *MockUserRepository) FindByEmail(email string, user *model.User) error {
	args := m.Called(email, user)
	if args.Get(0) != nil {
		*user = *args.Get(0).(*model.User)
	}
	return args.Error(1)
}

func (m *MockUserRepository) Create(tx interface{}, user *model.User) error {
	args := m.Called(tx, user)
	if args.Get(0) != nil {
		*user = *args.Get(0).(*model.User)
	}
	return args.Error(1)
}

func (m *MockUserRepository) Update(userID uuid.UUID, user *model.User) error {
	args := m.Called(userID, user)
	if args.Get(0) != nil {
		*user = *args.Get(0).(*model.User)
	}
	return args.Error(1)
}

func (m *MockUserRepository) Delete(userID uuid.UUID) error {
	args := m.Called(userID)
	return args.Error(0)
}

func TestUserService_Show(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockUserRepository)
		expectedError string
	}{
		{
			name: "success get user by ID",
			id:   userID,
			setupMock: func(m *MockUserRepository) {
				user := &model.User{
					ID:        userID,
					Email:     "test@example.com",
					FirstName: "Test",
					LastName:  "User",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("FindById", userID, mock.AnythingOfType("*model.User")).Return(user, nil).Run(func(args mock.Arguments) {
					userPtr := args.Get(1).(*model.User)
					*userPtr = *user
				})
			},
			expectedError: "",
		},
		{
			name: "error from repository",
			id:   userID,
			setupMock: func(m *MockUserRepository) {
				m.On("FindById", userID, mock.AnythingOfType("*model.User")).Return(nil, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)

			service := &UserService{
				repository: mockRepo,
			}
			result, err := service.Show(tt.id)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, userID.String(), result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_Delete(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockUserRepository)
		expectedError string
	}{
		{
			name: "success delete user",
			id:   userID,
			setupMock: func(m *MockUserRepository) {
				m.On("Delete", userID).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "error user not found",
			id:   userID,
			setupMock: func(m *MockUserRepository) {
				m.On("Delete", userID).Return(assert.AnError)
			},
			expectedError: "User not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)

			service := &UserService{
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

func TestUserService_Update(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		req           *UpdateUserRequest
		setupMock     func(*MockUserRepository)
		expectedError string
	}{
		{
			name: "success update user",
			id:   userID,
			req: &UpdateUserRequest{
				Email:     "updated@example.com",
				FirstName: "Updated",
				LastName:  "User",
			},
			setupMock: func(m *MockUserRepository) {
				existingUser := &model.User{
					ID:        userID,
					Email:     "old@example.com",
					FirstName: "Old",
					LastName:  "User",
				}
				emptyUser := &model.User{}
				m.On("FindById", userID, mock.AnythingOfType("*model.User")).Return(existingUser, nil).Run(func(args mock.Arguments) {
					userPtr := args.Get(1).(*model.User)
					*userPtr = *existingUser
				})
				m.On("FindByEmail", "updated@example.com", mock.AnythingOfType("*model.User")).Return(emptyUser, nil).Run(func(args mock.Arguments) {
					userPtr := args.Get(1).(*model.User)
					*userPtr = *emptyUser
				})
				updatedUser := &model.User{
					ID:        userID,
					Email:     "updated@example.com",
					FirstName: "Updated",
					LastName:  "User",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("Update", userID, mock.AnythingOfType("*model.User")).Return(updatedUser, nil).Run(func(args mock.Arguments) {
					userPtr := args.Get(1).(*model.User)
					*userPtr = *updatedUser
				})
			},
			expectedError: "",
		},
		{
			name: "error user not found",
			id:   userID,
			req: &UpdateUserRequest{
				Email:     "updated@example.com",
				FirstName: "Updated",
				LastName:  "User",
			},
			setupMock: func(m *MockUserRepository) {
				m.On("FindById", userID, mock.AnythingOfType("*model.User")).Return(nil, assert.AnError)
			},
			expectedError: "User not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)

			service := &UserService{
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


func TestUserService_Index(t *testing.T) {
	tests := []struct {
		name          string
		req           *helper.PaginationRequest
		setupMock     func(*MockUserRepository)
		expectedError string
	}{
		{
			name: "success list users",
			req: &helper.PaginationRequest{
				Page:     1,
				PageSize: 10,
			},
			setupMock: func(m *MockUserRepository) {
				paginated := dt.PaginatedResponse[model.User]{
					Records: []model.User{
						{
							ID:        uuid.New(),
							Email:     "user1@example.com",
							FirstName: "User",
							LastName:  "One",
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
			setupMock: func(m *MockUserRepository) {
				m.On("GetPaginated", mock.AnythingOfType("*dt.Request")).Return(dt.PaginatedResponse[model.User]{}, assert.AnError)
			},
			expectedError: "assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)

			service := &UserService{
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
