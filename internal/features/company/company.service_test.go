package company

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"testing"
	"time"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockCompanyRepository is a mock implementation of IRepository
type MockCompanyRepository struct {
	mock.Mock
}

func (m *MockCompanyRepository) GetPaginated(req *dt.Request) (dt.PaginatedResponse[model.Company], error) {
	args := m.Called(req)
	return args.Get(0).(dt.PaginatedResponse[model.Company]), args.Error(1)
}

func (m *MockCompanyRepository) FindById(companyID uuid.UUID, company *model.Company) error {
	args := m.Called(companyID, company)
	if args.Get(0) != nil {
		*company = *args.Get(0).(*model.Company)
	}
	return args.Error(1)
}

func (m *MockCompanyRepository) FindByName(name string, company *model.Company) error {
	args := m.Called(name, company)
	if args.Get(0) != nil {
		*company = *args.Get(0).(*model.Company)
	}
	return args.Error(1)
}

func (m *MockCompanyRepository) Create(tx interface{}, company *model.Company) error {
	args := m.Called(tx, company)
	if args.Get(0) != nil {
		*company = *args.Get(0).(*model.Company)
	}
	return args.Error(1)
}

func (m *MockCompanyRepository) Update(companyID uuid.UUID, company *model.Company) error {
	args := m.Called(companyID, company)
	if args.Get(0) != nil {
		*company = *args.Get(0).(*model.Company)
	}
	return args.Error(1)
}

func (m *MockCompanyRepository) Delete(companyID uuid.UUID) error {
	args := m.Called(companyID)
	return args.Error(0)
}

func TestCompanyService_Show(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockCompanyRepository)
		expectedError string
	}{
		{
			name: "success get company by ID",
			id:   companyID,
			setupMock: func(m *MockCompanyRepository) {
				company := &model.Company{
					ID:        companyID,
					Name:      "Test Company",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("FindById", companyID, mock.AnythingOfType("*model.Company")).Return(company, nil).Run(func(args mock.Arguments) {
					companyPtr := args.Get(1).(*model.Company)
					*companyPtr = *company
				})
			},
			expectedError: "",
		},
		{
			name: "error company not found",
			id:   companyID,
			setupMock: func(m *MockCompanyRepository) {
				m.On("FindById", companyID, mock.AnythingOfType("*model.Company")).Return(nil, gorm.ErrRecordNotFound)
			},
			expectedError: "Company not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCompanyRepository)
			tt.setupMock(mockRepo)

			service := &CompanyService{
				repository: mockRepo,
			}
			result, err := service.Show(tt.id)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Nil(t, result)
				customErr, ok := err.(*helper.CustomError)
				if ok {
					assert.Equal(t, 404, customErr.Code)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, companyID.String(), result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestCompanyService_Delete(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		setupMock     func(*MockCompanyRepository)
		expectedError string
	}{
		{
			name: "success delete company",
			id:   companyID,
			setupMock: func(m *MockCompanyRepository) {
				m.On("Delete", companyID).Return(nil)
			},
			expectedError: "",
		},
		{
			name: "error company not found",
			id:   companyID,
			setupMock: func(m *MockCompanyRepository) {
				m.On("Delete", companyID).Return(assert.AnError)
			},
			expectedError: "Company not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCompanyRepository)
			tt.setupMock(mockRepo)

			service := &CompanyService{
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

func TestCompanyService_Update(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name          string
		id            uuid.UUID
		req           *UpdateCompanyRequest
		setupMock     func(*MockCompanyRepository)
		expectedError string
	}{
		{
			name: "success update company",
			id:   companyID,
			req: &UpdateCompanyRequest{
				Name: "Updated Company",
			},
			setupMock: func(m *MockCompanyRepository) {
				existingCompany := &model.Company{
					ID:   companyID,
					Name: "Old Company",
				}
				emptyCompany := &model.Company{}
				m.On("FindById", companyID, mock.AnythingOfType("*model.Company")).Return(existingCompany, nil).Run(func(args mock.Arguments) {
					companyPtr := args.Get(1).(*model.Company)
					*companyPtr = *existingCompany
				})
				m.On("FindByName", "Updated Company", mock.AnythingOfType("*model.Company")).Return(emptyCompany, nil).Run(func(args mock.Arguments) {
					companyPtr := args.Get(1).(*model.Company)
					*companyPtr = *emptyCompany
				})
				updatedCompany := &model.Company{
					ID:        companyID,
					Name:      "Updated Company",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				m.On("Update", companyID, mock.AnythingOfType("*model.Company")).Return(updatedCompany, nil).Run(func(args mock.Arguments) {
					companyPtr := args.Get(1).(*model.Company)
					*companyPtr = *updatedCompany
				})
			},
			expectedError: "",
		},
		{
			name: "error company not found",
			id:   companyID,
			req: &UpdateCompanyRequest{
				Name: "Updated Company",
			},
			setupMock: func(m *MockCompanyRepository) {
				m.On("FindById", companyID, mock.AnythingOfType("*model.Company")).Return(nil, gorm.ErrRecordNotFound)
			},
			expectedError: "Company not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCompanyRepository)
			tt.setupMock(mockRepo)

			service := &CompanyService{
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



