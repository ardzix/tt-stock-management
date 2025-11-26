package stock

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"StockManagementServer/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockStockService is a mock implementation of StockService
type MockStockService struct {
	mock.Mock
}

func (m *MockStockService) CreateTransaction(ctx context.Context, companyID, userID uuid.UUID, req *CreateStockTransactionRequest, idempotencyKey string) (*StockTransactionResponse, error) {
	args := m.Called(ctx, companyID, userID, req, idempotencyKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*StockTransactionResponse), args.Error(1)
}

func (m *MockStockService) GetTransactionByID(ctx context.Context, id uuid.UUID, companyID uuid.UUID) (*StockTransactionResponse, error) {
	args := m.Called(ctx, id, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*StockTransactionResponse), args.Error(1)
}

func (m *MockStockService) ListTransactions(ctx context.Context, companyID uuid.UUID, req *ListStockTransactionRequest) (*ListStockTransactionResponse, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListStockTransactionResponse), args.Error(1)
}

func (m *MockStockService) ListOnHandStock(ctx context.Context, companyID uuid.UUID, req *OnHandStockRequest) (*ListOnHandStockResponse, error) {
	args := m.Called(ctx, companyID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListOnHandStockResponse), args.Error(1)
}

func setupTestApp(handler *StockHandler, companyID, userID *uuid.UUID) *fiber.App {
	app := fiber.New()
	if companyID != nil && userID != nil {
		app.Use(func(c *fiber.Ctx) error {
			user := &model.User{
				ID:        *userID,
				CompanyID: *companyID,
			}
			c.Locals("user", user)
			c.Locals("company_id", *companyID) // Set company_id for GetCompanyIDFromFiberContext
			return c.Next()
		})
	}
	app.Post("/stock/transactions", handler.CreateTransaction)
	app.Get("/stock/transactions/:id", handler.GetTransactionByID)
	app.Get("/stock/transactions", handler.ListTransactions)
	app.Get("/stock/on-hand", handler.ListOnHandStock)
	return app
}

func TestNewStockHandler(t *testing.T) {
	mockService := new(MockStockService)
	handler := NewStockHandler(mockService)
	assert.NotNil(t, handler)
	assert.NotNil(t, handler.validate)
}

func TestStockHandler_GetTransactionByID(t *testing.T) {
	trxID := uuid.New()
	companyID := uuid.New()
	userID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		userID         *uuid.UUID
		id             string
		setupMock      func(*MockStockService)
		expectedStatus int
	}{
		{
			name:      "success get transaction by ID",
			companyID: &companyID,
			userID:    &userID,
			id:        trxID.String(),
			setupMock: func(m *MockStockService) {
				response := &StockTransactionResponse{
					ID:       trxID,
					TrxNo:    "IN-20240101-12345",
					TrxType:  model.TrxTypeIn,
					TrxDate:  time.Now(),
				}
				m.On("GetTransactionByID", mock.Anything, trxID, companyID).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			userID:         nil,
			id:             trxID.String(),
			setupMock:      func(m *MockStockService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "error invalid UUID",
			companyID:      &companyID,
			userID:         &userID,
			id:             "invalid-uuid",
			setupMock:      func(m *MockStockService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "error transaction not found - returns 404",
			companyID: &companyID,
			userID:    &userID,
			id:        trxID.String(),
			setupMock: func(m *MockStockService) {
				m.On("GetTransactionByID", mock.Anything, trxID, companyID).Return(nil, errors.New("transaction not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockStockService)
			tt.setupMock(mockService)

			handler := NewStockHandler(mockService)
			app := setupTestApp(handler, tt.companyID, tt.userID)

			req := httptest.NewRequest(http.MethodGet, "/stock/transactions/"+tt.id, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestStockHandler_ListTransactions(t *testing.T) {
	companyID := uuid.New()
	userID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		userID         *uuid.UUID
		queryParams    string
		setupMock      func(*MockStockService)
		expectedStatus int
	}{
		{
			name:        "success list transactions",
			companyID:   &companyID,
			userID:      &userID,
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockStockService) {
				response := &ListStockTransactionResponse{
					Data:       []StockTransactionResponse{},
					Total:      0,
					Page:       1,
					Limit:      10,
					TotalPages: 0,
				}
				m.On("ListTransactions", mock.Anything, companyID, mock.AnythingOfType("*stock.ListStockTransactionRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			userID:         nil,
			queryParams:    "?page=1&limit=10",
			setupMock:      func(m *MockStockService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "error service returns error",
			companyID:   &companyID,
			userID:      &userID,
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockStockService) {
				m.On("ListTransactions", mock.Anything, companyID, mock.AnythingOfType("*stock.ListStockTransactionRequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockStockService)
			tt.setupMock(mockService)

			handler := NewStockHandler(mockService)
			app := setupTestApp(handler, tt.companyID, tt.userID)

			req := httptest.NewRequest(http.MethodGet, "/stock/transactions"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestStockHandler_ListOnHandStock(t *testing.T) {
	companyID := uuid.New()
	userID := uuid.New()
	tests := []struct {
		name           string
		companyID      *uuid.UUID
		userID         *uuid.UUID
		queryParams    string
		setupMock      func(*MockStockService)
		expectedStatus int
	}{
		{
			name:        "success list on hand stock",
			companyID:   &companyID,
			userID:      &userID,
			queryParams: "?page=1&limit=10",
			setupMock: func(m *MockStockService) {
				response := &ListOnHandStockResponse{
					Data:       []OnHandStockResponse{},
					Total:      0,
					Page:       1,
					Limit:      10,
					TotalPages: 0,
				}
				m.On("ListOnHandStock", mock.Anything, companyID, mock.AnythingOfType("*stock.OnHandStockRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error unauthorized - missing company ID",
			companyID:      nil,
			userID:         nil,
			queryParams:    "?page=1&limit=10",
			setupMock:      func(m *MockStockService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockStockService)
			tt.setupMock(mockService)

			handler := NewStockHandler(mockService)
			app := setupTestApp(handler, tt.companyID, tt.userID)

			req := httptest.NewRequest(http.MethodGet, "/stock/on-hand"+tt.queryParams, nil)
			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

