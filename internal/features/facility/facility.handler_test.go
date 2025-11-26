package facility

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"StockManagementServer/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockFacilityService is a mock implementation of FacilityService
type MockFacilityService struct {
	mock.Mock
}

func (m *MockFacilityService) Create(ctx context.Context, companyID uuid.UUID, req *CreateFacilityRequest) (*FacilityResponse, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FacilityResponse), args.Error(1)
}

func (m *MockFacilityService) GetByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*FacilityResponse, error) {
	args := m.Called(ctx, id, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FacilityResponse), args.Error(1)
}

func (m *MockFacilityService) List(ctx context.Context, companyID uuid.UUID, req *ListFacilityRequest) (*ListFacilityResponse, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListFacilityResponse), args.Error(1)
}

func (m *MockFacilityService) Update(ctx context.Context, id uuid.UUID, companyID uuid.UUID, req *UpdateFacilityRequest) (*FacilityResponse, error) {
	args := m.Called(ctx, id, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FacilityResponse), args.Error(1)
}

func (m *MockFacilityService) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	args := m.Called(ctx, id, companyID)
	return args.Error(0)
}

func setupTestApp(handler *FacilityHandler, companyID *uuid.UUID) *fiber.App {
	app := fiber.New()
	if companyID != nil {
		app.Use(func(c *fiber.Ctx) error {
			user := &model.User{
				ID:        uuid.New(),
				CompanyID: *companyID,
			}
			c.Locals("user", user)
			c.Locals("company_id", *companyID) // Set company_id for GetCompanyIDFromFiberContext
			return c.Next()
		})
	}
	app.Post("/facilities", handler.Create)
	app.Get("/facilities/:id", handler.GetByID)
	app.Get("/facilities", handler.List)
	app.Put("/facilities/:id", handler.Update)
	app.Delete("/facilities/:id", handler.Delete)
	return app
}

func TestNewFacilityHandler(t *testing.T) {
	mockService := new(MockFacilityService)
	handler := NewFacilityHandler(mockService)
	assert.NotNil(t, handler)
	assert.NotNil(t, handler.validate)
}

func TestFacilityHandler_Create(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		requestBody    interface{}
		setupMock      func(*MockFacilityService)
		expectedStatus int
	}{
		{
			name:      "success create facility",
			companyID: &companyID,
			requestBody: CreateFacilityRequest{
				Code:    "WH001",
				Name:    "Warehouse 1",
				Address: "Jakarta",
			},
			setupMock: func(m *MockFacilityService) {
				response := &FacilityResponse{
					ID:        uuid.New(),
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Warehouse 1",
					Status:    "active",
				}
				m.On("Create", mock.Anything, companyID, mock.AnythingOfType("*facility.CreateFacilityRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			requestBody:    CreateFacilityRequest{},
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "error invalid request body",
			companyID: &companyID,
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error validation failed",
			companyID: &companyID,
			requestBody: CreateFacilityRequest{
				Code: "", // required field missing
				Name: "Warehouse 1",
			},
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error service returns error",
			companyID: &companyID,
			requestBody: CreateFacilityRequest{
				Code:    "WH001",
				Name:    "Warehouse 1",
				Address: "Jakarta",
			},
			setupMock: func(m *MockFacilityService) {
				m.On("Create", mock.Anything, companyID, mock.AnythingOfType("*facility.CreateFacilityRequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockFacilityService)
			tt.setupMock(mockService)

			handler := NewFacilityHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/facilities", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestFacilityHandler_GetByID(t *testing.T) {
	facilityID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		id             string
		setupMock      func(*MockFacilityService)
		expectedStatus int
	}{
		{
			name:      "success get facility by ID",
			companyID: &companyID,
			id:        facilityID.String(),
			setupMock: func(m *MockFacilityService) {
				response := &FacilityResponse{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Warehouse 1",
					Status:    "active",
				}
				m.On("GetByID", mock.Anything, facilityID, companyID).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			id:             facilityID.String(),
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "error invalid UUID",
			companyID:      &companyID,
			id:             "invalid-uuid",
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error facility not found - returns 404",
			companyID: &companyID,
			id:        facilityID.String(),
			setupMock: func(m *MockFacilityService) {
				m.On("GetByID", mock.Anything, facilityID, companyID).Return(nil, errors.New("facility not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "error service returns other error",
			companyID: &companyID,
			id:        facilityID.String(),
			setupMock: func(m *MockFacilityService) {
				m.On("GetByID", mock.Anything, facilityID, companyID).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockFacilityService)
			tt.setupMock(mockService)

			handler := NewFacilityHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/facilities/"+tt.id, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestFacilityHandler_List(t *testing.T) {
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		queryParams    string
		setupMock      func(*MockFacilityService)
		expectedStatus int
	}{
		{
			name:        "success list facilities",
			companyID:   &companyID,
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockFacilityService) {
				response := &ListFacilityResponse{
					Data:       []FacilityResponse{},
					Total:      0,
					Page:       1,
					Limit:      10,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, companyID, mock.AnythingOfType("*facility.ListFacilityRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			queryParams:    "?page=1&limit=10",
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "error service returns error",
			companyID:   &companyID,
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockFacilityService) {
				m.On("List", mock.Anything, companyID, mock.AnythingOfType("*facility.ListFacilityRequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:        "error invalid query parameters",
			companyID:   &companyID,
			queryParams: "?page=invalid&limit=abc",
			setupMock:   func(m *MockFacilityService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "success list with search param",
			companyID:   &companyID,
			queryParams: "?search=WH001",
			setupMock: func(m *MockFacilityService) {
				response := &ListFacilityResponse{
					Data:       []FacilityResponse{},
					Total:      0,
					Page:       0,
					Limit:      0,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, companyID, mock.AnythingOfType("*facility.ListFacilityRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "success list with status filter",
			companyID:   &companyID,
			queryParams: "?status=inactive",
			setupMock: func(m *MockFacilityService) {
				response := &ListFacilityResponse{
					Data:       []FacilityResponse{},
					Total:      0,
					Page:       0,
					Limit:      0,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, companyID, mock.AnythingOfType("*facility.ListFacilityRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockFacilityService)
			tt.setupMock(mockService)

			handler := NewFacilityHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodGet, "/facilities"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestFacilityHandler_Update(t *testing.T) {
	facilityID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		id             string
		requestBody    interface{}
		setupMock      func(*MockFacilityService)
		expectedStatus int
	}{
		{
			name:      "success update facility",
			companyID: &companyID,
			id:        facilityID.String(),
			requestBody: UpdateFacilityRequest{
				Name:    "Updated Warehouse",
				Address: "Updated Address",
				Status:  "active",
			},
			setupMock: func(m *MockFacilityService) {
				response := &FacilityResponse{
					ID:        facilityID,
					CompanyID: companyID,
					Code:      "WH001",
					Name:      "Updated Warehouse",
					Status:    "active",
				}
				m.On("Update", mock.Anything, facilityID, companyID, mock.AnythingOfType("*facility.UpdateFacilityRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			id:             facilityID.String(),
			requestBody:    UpdateFacilityRequest{},
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "error invalid UUID",
			companyID:      &companyID,
			id:             "invalid-uuid",
			requestBody:    UpdateFacilityRequest{},
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error facility not found - returns 404",
			companyID: &companyID,
			id:        facilityID.String(),
			requestBody: UpdateFacilityRequest{
				Name:   "Updated Warehouse",
				Status: "active",
			},
			setupMock: func(m *MockFacilityService) {
				m.On("Update", mock.Anything, facilityID, companyID, mock.AnythingOfType("*facility.UpdateFacilityRequest")).Return(nil, errors.New("facility not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockFacilityService)
			tt.setupMock(mockService)

			handler := NewFacilityHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPut, "/facilities/"+tt.id, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestFacilityHandler_Delete(t *testing.T) {
	facilityID := uuid.New()
	companyID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		id             string
		setupMock      func(*MockFacilityService)
		expectedStatus int
	}{
		{
			name:      "success delete facility",
			companyID: &companyID,
			id:        facilityID.String(),
			setupMock: func(m *MockFacilityService) {
				m.On("Delete", mock.Anything, facilityID, companyID).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			id:             facilityID.String(),
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "error invalid UUID",
			companyID:      &companyID,
			id:             "invalid-uuid",
			setupMock:      func(m *MockFacilityService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error facility not found - returns 404",
			companyID: &companyID,
			id:        facilityID.String(),
			setupMock: func(m *MockFacilityService) {
				m.On("Delete", mock.Anything, facilityID, companyID).Return(errors.New("facility not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "error cannot delete facility with existing stock - returns 400",
			companyID: &companyID,
			id:        facilityID.String(),
			setupMock: func(m *MockFacilityService) {
				m.On("Delete", mock.Anything, facilityID, companyID).Return(errors.New("cannot delete facility with existing stock"))
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockFacilityService)
			tt.setupMock(mockService)

			handler := NewFacilityHandler(mockService)
			app := setupTestApp(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodDelete, "/facilities/"+tt.id, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

