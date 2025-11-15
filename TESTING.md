# Unit Testing Guide

Dokumen ini menjelaskan cara menjalankan dan menambahkan unit test untuk aplikasi Stock Management.

## Struktur Testing

Unit test menggunakan:
- **testify/assert**: Untuk assertions
- **testify/mock**: Untuk mocking dependencies
- **Go testing package**: Framework testing standar Go

## Menjalankan Test

### Menjalankan semua test
```bash
go test ./...
```

### Menjalankan test dengan verbose output
```bash
go test ./... -v
```

### Menjalankan test dengan coverage
```bash
go test ./... -cover
```

### Menjalankan test dengan coverage report
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Menjalankan test untuk package tertentu
```bash
go test ./internal/features/sku -v
```

### Menjalankan test spesifik
```bash
go test ./internal/features/sku -v -run TestSKUService_Create
```

## Test yang Tersedia

### SKU Feature
- **Service Tests** (`sku.service_test.go`):
  - `TestSKUService_Create`: Test create SKU (success & error cases)
  - `TestSKUService_GetByID`: Test get SKU by ID (success & error cases)
  - `TestSKUService_List`: Test list SKUs (with pagination & search)
  - `TestSKUService_Update`: Test update SKU (success & error cases)
  - `TestSKUService_Delete`: Test delete SKU (success & error cases)

- **Handler Tests** (`sku.handler_test.go`):
  - `TestSKUHandler_Create`: Test HTTP handler untuk create SKU
  - `TestSKUHandler_GetByID`: Test HTTP handler untuk get SKU by ID
  - `TestSKUHandler_List`: Test HTTP handler untuk list SKUs
  - `TestSKUHandler_Update`: Test HTTP handler untuk update SKU
  - `TestSKUHandler_Delete`: Test HTTP handler untuk delete SKU

## Coverage

Current coverage untuk SKU feature: **54.1%**

## Menambahkan Test Baru

### 1. Buat Mock untuk Dependencies

```go
type MockRepository struct {
    mock.Mock
}

func (m *MockRepository) MethodName(ctx context.Context, param string) (*Model, error) {
    args := m.Called(ctx, param)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*Model), args.Error(1)
}
```

### 2. Buat Test Cases

```go
func TestService_MethodName(t *testing.T) {
    tests := []struct {
        name          string
        input         string
        setupMock     func(*MockRepository)
        expectedError string
    }{
        {
            name:  "success case",
            input: "test",
            setupMock: func(m *MockRepository) {
                m.On("MethodName", mock.Anything, "test").Return(&Model{}, nil)
            },
            expectedError: "",
        },
        {
            name:  "error case",
            input: "test",
            setupMock: func(m *MockRepository) {
                m.On("MethodName", mock.Anything, "test").Return(nil, errors.New("error"))
            },
            expectedError: "error",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := new(MockRepository)
            tt.setupMock(mockRepo)

            service := NewService(mockRepo)
            result, err := service.MethodName(context.Background(), tt.input)

            if tt.expectedError != "" {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.expectedError)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, result)
            }

            mockRepo.AssertExpectations(t)
        })
    }
}
```

### 3. Test Handler dengan Fiber

```go
func TestHandler_MethodName(t *testing.T) {
    mockService := new(MockService)
    handler := NewHandler(mockService)
    app := fiber.New()
    app.Post("/endpoint", handler.MethodName)

    body, _ := json.Marshal(Request{})
    req := httptest.NewRequest(http.MethodPost, "/endpoint", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")

    resp, err := app.Test(req)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
}
```

## Best Practices

1. **Gunakan Table-Driven Tests**: Lebih mudah untuk menambah test cases baru
2. **Mock Dependencies**: Jangan test dengan database/API real, gunakan mock
3. **Test Error Cases**: Pastikan semua error cases di-cover
4. **Assert Expectations**: Pastikan mock methods dipanggil dengan benar
5. **Isolated Tests**: Setiap test harus independen dan tidak bergantung pada test lain
6. **Clear Test Names**: Gunakan nama test yang jelas dan deskriptif

## Dependencies

Test dependencies sudah ditambahkan ke `go.mod`:
- `github.com/stretchr/testify/assert`
- `github.com/stretchr/testify/mock`

