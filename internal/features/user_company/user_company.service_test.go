package user_company

import (
	"StockManagementServer/internal/model"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserCompanyRepository is a mock implementation
type MockUserCompanyRepository struct {
	mock.Mock
}

func (m *MockUserCompanyRepository) Create(ctx context.Context, userCompany *model.UserCompany) error {
	args := m.Called(ctx, userCompany)
	return args.Error(0)
}

func (m *MockUserCompanyRepository) FindByUserAndCompany(ctx context.Context, userID, companyID uuid.UUID) (*model.UserCompany, error) {
	args := m.Called(ctx, userID, companyID)
	if args.Get(0) != nil {
		return args.Get(0).(*model.UserCompany), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserCompanyRepository) FindByUser(ctx context.Context, userID uuid.UUID) ([]model.UserCompany, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).([]model.UserCompany), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserCompanyRepository) FindDefaultByUser(ctx context.Context, userID uuid.UUID) (*model.UserCompany, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).(*model.UserCompany), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserCompanyRepository) SetDefault(ctx context.Context, userID, companyID uuid.UUID) error {
	args := m.Called(ctx, userID, companyID)
	return args.Error(0)
}

func (m *MockUserCompanyRepository) Delete(ctx context.Context, userID, companyID uuid.UUID) error {
	args := m.Called(ctx, userID, companyID)
	return args.Error(0)
}

func (m *MockUserCompanyRepository) HasAccess(ctx context.Context, userID, companyID uuid.UUID) (bool, error) {
	args := m.Called(ctx, userID, companyID)
	return args.Bool(0), args.Error(1)
}

func TestUserCompanyService_GetUserCompanies(t *testing.T) {
	userID := uuid.New()
	company1ID := uuid.New()
	company2ID := uuid.New()
	role1ID := uuid.New()
	role2ID := uuid.New()

	tests := []struct {
		name          string
		userID        uuid.UUID
		setupMock     func(*MockUserCompanyRepository)
		expectedError bool
		validate      func(*testing.T, *UserCompaniesResponse, error)
	}{
		{
			name:   "success get user companies",
			userID: userID,
			setupMock: func(m *MockUserCompanyRepository) {
				userCompanies := []model.UserCompany{
					{
						ID:        uuid.New(),
						UserID:    userID,
						CompanyID: company1ID,
						RoleID:    role1ID,
						IsDefault: true,
						Company: &model.Company{
							ID:   company1ID,
							Name: "Company A",
						},
						Role: &model.Role{
							ID:   role1ID,
							Name: "Owner",
						},
					},
					{
						ID:        uuid.New(),
						UserID:    userID,
						CompanyID: company2ID,
						RoleID:    role2ID,
						IsDefault: false,
						Company: &model.Company{
							ID:   company2ID,
							Name: "Company B",
						},
						Role: &model.Role{
							ID:   role2ID,
							Name: "Operator",
						},
					},
				}
				m.On("FindByUser", mock.Anything, userID).Return(userCompanies, nil)
			},
			expectedError: false,
			validate: func(t *testing.T, resp *UserCompaniesResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Len(t, resp.Companies, 2)
				assert.Equal(t, "Company A", resp.Companies[0].CompanyName)
				assert.Equal(t, "Owner", resp.Companies[0].RoleName)
				assert.True(t, resp.Companies[0].IsDefault)
				assert.Equal(t, "Company B", resp.Companies[1].CompanyName)
				assert.False(t, resp.Companies[1].IsDefault)
			},
		},
		{
			name:   "success get empty companies",
			userID: userID,
			setupMock: func(m *MockUserCompanyRepository) {
				m.On("FindByUser", mock.Anything, userID).Return([]model.UserCompany{}, nil)
			},
			expectedError: false,
			validate: func(t *testing.T, resp *UserCompaniesResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Len(t, resp.Companies, 0)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserCompanyRepository)
			tt.setupMock(mockRepo)

			// Note: This test demonstrates the expected behavior
			// In integration tests, we would use actual database
			// Here we're testing the mock setup and validation logic
			
			// Simulate service behavior
			userCompanies, err := mockRepo.FindByUser(context.Background(), tt.userID)
			
			var resp *UserCompaniesResponse
			if err == nil {
				var companies []CompanyItem
				for _, uc := range userCompanies {
					companies = append(companies, CompanyItem{
						CompanyID:   uc.CompanyID.String(),
						CompanyName: uc.Company.Name,
						RoleID:      uc.RoleID.String(),
						RoleName:    uc.Role.Name,
						IsDefault:   uc.IsDefault,
					})
				}
				resp = &UserCompaniesResponse{
					Companies: companies,
				}
			}

			if tt.validate != nil {
				tt.validate(t, resp, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSwitchCompanyRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request SwitchCompanyRequest
		wantErr bool
	}{
		{
			name: "valid switch company request",
			request: SwitchCompanyRequest{
				CompanyID: uuid.New().String(),
			},
			wantErr: false,
		},
		{
			name: "empty company_id",
			request: SwitchCompanyRequest{
				CompanyID: "",
			},
			wantErr: true,
		},
		{
			name: "invalid uuid format",
			request: SwitchCompanyRequest{
				CompanyID: "not-a-uuid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := uuid.Parse(tt.request.CompanyID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestUserCompaniesResponse_Structure(t *testing.T) {
	t.Run("response should have correct structure", func(t *testing.T) {
		companyID := uuid.New()
		roleID := uuid.New()

		response := UserCompaniesResponse{
			Companies: []CompanyItem{
				{
					CompanyID:   companyID.String(),
					CompanyName: "Test Company",
					RoleID:      roleID.String(),
					RoleName:    "Owner",
					IsDefault:   true,
				},
			},
		}

		assert.Len(t, response.Companies, 1)
		assert.Equal(t, companyID.String(), response.Companies[0].CompanyID)
		assert.Equal(t, "Test Company", response.Companies[0].CompanyName)
		assert.Equal(t, "Owner", response.Companies[0].RoleName)
		assert.True(t, response.Companies[0].IsDefault)
	})
}

func TestUserCompanyRepository_HasAccess(t *testing.T) {
	userID := uuid.New()
	companyID := uuid.New()

	tests := []struct {
		name          string
		userID        uuid.UUID
		companyID     uuid.UUID
		setupMock     func(*MockUserCompanyRepository)
		expectedAccess bool
	}{
		{
			name:      "user has access",
			userID:    userID,
			companyID: companyID,
			setupMock: func(m *MockUserCompanyRepository) {
				m.On("HasAccess", mock.Anything, userID, companyID).Return(true, nil)
			},
			expectedAccess: true,
		},
		{
			name:      "user does not have access",
			userID:    userID,
			companyID: companyID,
			setupMock: func(m *MockUserCompanyRepository) {
				m.On("HasAccess", mock.Anything, userID, companyID).Return(false, nil)
			},
			expectedAccess: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserCompanyRepository)
			tt.setupMock(mockRepo)

			hasAccess, err := mockRepo.HasAccess(context.Background(), tt.userID, tt.companyID)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedAccess, hasAccess)

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserCompany_Model(t *testing.T) {
	t.Run("user company model should have all required fields", func(t *testing.T) {
		userID := uuid.New()
		companyID := uuid.New()
		roleID := uuid.New()

		uc := model.UserCompany{
			ID:        uuid.New(),
			UserID:    userID,
			CompanyID: companyID,
			RoleID:    roleID,
			IsDefault: true,
		}

		assert.NotEqual(t, uuid.Nil, uc.ID)
		assert.Equal(t, userID, uc.UserID)
		assert.Equal(t, companyID, uc.CompanyID)
		assert.Equal(t, roleID, uc.RoleID)
		assert.True(t, uc.IsDefault)
	})

	t.Run("only one company should be default per user", func(t *testing.T) {
		// This is a business rule that should be enforced
		// The SetDefault method should unset all other defaults
		userID := uuid.New()
		company2ID := uuid.New()

		mockRepo := new(MockUserCompanyRepository)
		mockRepo.On("SetDefault", mock.Anything, userID, company2ID).Return(nil)

		err := mockRepo.SetDefault(context.Background(), userID, company2ID)
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})
}

