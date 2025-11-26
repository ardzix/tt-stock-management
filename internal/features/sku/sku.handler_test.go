package sku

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

// MockSKUService is a mock implementation of SKUService
type MockSKUService struct {
	mock.Mock
}

func (m *MockSKUService) Create(ctx context.Context, req *CreateSKURequest) (*SKUResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SKUResponse), args.Error(1)
}

func (m *MockSKUService) GetByID(ctx context.Context, id uuid.UUID) (*SKUResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SKUResponse), args.Error(1)
}

func (m *MockSKUService) List(ctx context.Context, req *ListSKURequest) (*ListSKUResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListSKUResponse), args.Error(1)
}

func (m *MockSKUService) Update(ctx context.Context, id uuid.UUID, req *UpdateSKURequest) (*SKUResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SKUResponse), args.Error(1)
}

func (m *MockSKUService) Delete(ctx context.Context, id uuid.UUID, companyID uuid.UUID) error {
	args := m.Called(ctx, id, companyID)
	return args.Error(0)
}

func TestNewSKUHandler(t *testing.T) {
	mockService := new(MockSKUService)
	handler := NewSKUHandler(mockService)
	assert.NotNil(t, handler)
	assert.NotNil(t, handler.validate)
}

func setupTestApp(handler *SKUHandler) *fiber.App {
	app := fiber.New()
	app.Post("/skus", handler.Create)
	app.Get("/skus/:id", handler.GetByID)
	app.Get("/skus", handler.List)
	app.Put("/skus/:id", handler.Update)
	app.Delete("/skus/:id", handler.Delete)
	return app
}

func setupTestAppWithMiddleware(handler *SKUHandler, companyID *uuid.UUID) *fiber.App {
	app := fiber.New()
	// Add middleware to set user in context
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
	app.Post("/skus", handler.Create)
	app.Get("/skus/:id", handler.GetByID)
	app.Get("/skus", handler.List)
	app.Put("/skus/:id", handler.Update)
	app.Delete("/skus/:id", handler.Delete)
	return app
}

func TestSKUHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(*MockSKUService)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "success create SKU",
			requestBody: CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKUService) {
				response := &SKUResponse{
					ID:      uuid.New(),
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("Create", mock.Anything, mock.AnythingOfType("*sku.CreateSKURequest")).Return(response, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "error invalid request body",
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid request body",
		},
		{
			name: "error validation failed",
			requestBody: CreateSKURequest{
				SKUCode: "", // required field missing
				Name:    "Test SKU",
				Unit:    "pcs",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error service returns error",
			requestBody: CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock: func(m *MockSKUService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*sku.CreateSKURequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "error validation failed - name too long",
			requestBody: CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        string(make([]byte, 256)), // exceeds max length
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed - SKUCode too long",
			requestBody: CreateSKURequest{
				SKUCode:     string(make([]byte, 101)), // exceeds max length
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "pcs",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed - Unit too long",
			requestBody: CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        string(make([]byte, 51)), // exceeds max length
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed - missing Unit",
			requestBody: CreateSKURequest{
				SKUCode:     "SKU001",
				Name:        "Test SKU",
				Description: "Test Description",
				Unit:        "",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSKUService)
			tt.setupMock(mockService)

			handler := NewSKUHandler(mockService)
			app := setupTestApp(handler)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/skus", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestSKUHandler_GetByID(t *testing.T) {
	skuID := uuid.New()
	tests := []struct {
		name           string
		id             string
		setupMock      func(*MockSKUService)
		expectedStatus int
	}{
		{
			name: "success get SKU by ID",
			id:   skuID.String(),
			setupMock: func(m *MockSKUService) {
				response := &SKUResponse{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Test SKU",
					Status:  "active",
				}
				m.On("GetByID", mock.Anything, skuID).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error invalid UUID",
			id:             "invalid-uuid",
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error SKU not found - returns 404",
			id:   skuID.String(),
			setupMock: func(m *MockSKUService) {
				m.On("GetByID", mock.Anything, skuID).Return(nil, errors.New("SKU not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "error service returns other error",
			id:   skuID.String(),
			setupMock: func(m *MockSKUService) {
				m.On("GetByID", mock.Anything, skuID).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSKUService)
			tt.setupMock(mockService)

			handler := NewSKUHandler(mockService)
			app := setupTestApp(handler)

			req := httptest.NewRequest(http.MethodGet, "/skus/"+tt.id, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestSKUHandler_List(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupMock      func(*MockSKUService)
		expectedStatus int
	}{
		{
			name:        "success list SKUs",
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockSKUService) {
				response := &ListSKUResponse{
					Data:       []SKUResponse{},
					Total:      0,
					Page:       1,
					Limit:      10,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, mock.AnythingOfType("*sku.ListSKURequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "success list with search",
			queryParams: "?search=SKU001&page=1&limit=10",
			setupMock: func(m *MockSKUService) {
				response := &ListSKUResponse{
					Data:       []SKUResponse{},
					Total:      0,
					Page:       1,
					Limit:      10,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, mock.AnythingOfType("*sku.ListSKURequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "error service returns error",
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockSKUService) {
				m.On("List", mock.Anything, mock.AnythingOfType("*sku.ListSKURequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:        "success list with status filter",
			queryParams: "?status=active&page=1&limit=10",
			setupMock: func(m *MockSKUService) {
				response := &ListSKUResponse{
					Data:       []SKUResponse{},
					Total:      0,
					Page:       1,
					Limit:      10,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, mock.AnythingOfType("*sku.ListSKURequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "success list with empty query params",
			queryParams: "",
			setupMock: func(m *MockSKUService) {
				response := &ListSKUResponse{
					Data:       []SKUResponse{},
					Total:      0,
					Page:       0,
					Limit:      0,
					TotalPages: 0,
				}
				m.On("List", mock.Anything, mock.AnythingOfType("*sku.ListSKURequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "error invalid query parameters",
			queryParams: "?page=invalid&limit=abc",
			setupMock:   func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSKUService)
			tt.setupMock(mockService)

			handler := NewSKUHandler(mockService)
			app := setupTestApp(handler)

			req := httptest.NewRequest(http.MethodGet, "/skus"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestSKUHandler_Update(t *testing.T) {
	skuID := uuid.New()
	tests := []struct {
		name           string
		id             string
		requestBody    interface{}
		setupMock      func(*MockSKUService)
		expectedStatus int
	}{
		{
			name: "success update SKU",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "active",
			},
			setupMock: func(m *MockSKUService) {
				response := &SKUResponse{
					ID:      skuID,
					SKUCode: "SKU001",
					Name:    "Updated SKU",
					Status:  "active",
				}
				m.On("Update", mock.Anything, skuID, mock.AnythingOfType("*sku.UpdateSKURequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error invalid UUID",
			id:             "invalid-uuid",
			requestBody:    UpdateSKURequest{},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error invalid request body",
			id:   skuID.String(),
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:   "", // required field missing
				Status: "active",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed - invalid status",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "invalid_status",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed - missing Unit",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "",
				Status:      "active",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error validation failed - Unit too long",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        string(make([]byte, 51)), // exceeds max length
				Status:      "active",
			},
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error SKU not found - returns 404",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "active",
			},
			setupMock: func(m *MockSKUService) {
				m.On("Update", mock.Anything, skuID, mock.AnythingOfType("*sku.UpdateSKURequest")).Return(nil, errors.New("SKU not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "error service returns other error",
			id:   skuID.String(),
			requestBody: UpdateSKURequest{
				Name:        "Updated SKU",
				Description: "Updated Description",
				Unit:        "box",
				Status:      "active",
			},
			setupMock: func(m *MockSKUService) {
				m.On("Update", mock.Anything, skuID, mock.AnythingOfType("*sku.UpdateSKURequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSKUService)
			tt.setupMock(mockService)

			handler := NewSKUHandler(mockService)
			app := setupTestApp(handler)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPut, "/skus/"+tt.id, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestSKUHandler_Delete(t *testing.T) {
	skuID := uuid.New()
	companyID := uuid.New()

	tests := []struct {
		name           string
		id             string
		companyID      *uuid.UUID
		setupMock      func(*MockSKUService)
		expectedStatus int
	}{
		{
			name:           "error invalid UUID",
			id:             "invalid-uuid",
			companyID:      nil,
			setupMock:      func(m *MockSKUService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error unauthorized - missing company ID",
			id:        skuID.String(),
			companyID: nil,
			setupMock: func(m *MockSKUService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "success delete SKU",
			id:        skuID.String(),
			companyID: &companyID,
			setupMock: func(m *MockSKUService) {
				m.On("Delete", mock.Anything, skuID, companyID).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "error SKU not found - returns 404",
			id:        skuID.String(),
			companyID: &companyID,
			setupMock: func(m *MockSKUService) {
				m.On("Delete", mock.Anything, skuID, companyID).Return(errors.New("SKU not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "error cannot delete SKU with existing stock - returns 400",
			id:        skuID.String(),
			companyID: &companyID,
			setupMock: func(m *MockSKUService) {
				m.On("Delete", mock.Anything, skuID, companyID).Return(errors.New("cannot delete SKU with existing stock"))
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error service returns other error",
			id:        skuID.String(),
			companyID: &companyID,
			setupMock: func(m *MockSKUService) {
				m.On("Delete", mock.Anything, skuID, companyID).Return(assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSKUService)
			tt.setupMock(mockService)

			handler := NewSKUHandler(mockService)
			app := setupTestAppWithMiddleware(handler, tt.companyID)

			req := httptest.NewRequest(http.MethodDelete, "/skus/"+tt.id, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

