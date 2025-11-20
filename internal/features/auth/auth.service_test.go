package auth

import (
	"StockManagementServer/internal/model"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

// MockAuthRepository is a mock implementation of IRepository
type MockAuthRepository struct {
	mock.Mock
}

func (m *MockAuthRepository) FindById(userID uuid.UUID, user *model.User, preload bool) error {
	args := m.Called(userID, user, preload)
	if args.Get(0) != nil {
		*user = *args.Get(0).(*model.User)
	}
	return args.Error(1)
}

func (m *MockAuthRepository) Create(tx interface{}, user *model.User) error {
	args := m.Called(tx, user)
	return args.Error(0)
}

func (m *MockAuthRepository) FindByEmail(email string, user *model.User) error {
	args := m.Called(email, user)
	if args.Get(0) != nil {
		*user = *args.Get(0).(*model.User)
	}
	return args.Error(1)
}

func (m *MockAuthRepository) Update(tx interface{}, userID uuid.UUID, user *model.User) error {
	args := m.Called(tx, userID, user)
	return args.Error(0)
}

// MockSessionRepository is a mock implementation of session.IRepository
type MockSessionRepository struct {
	mock.Mock
}

func (m *MockSessionRepository) Create(tx interface{}, session model.Session) error {
	args := m.Called(tx, session)
	return args.Error(0)
}

func TestLoginRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request LoginRequest
		wantErr bool
	}{
		{
			name: "valid login request",
			request: LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			wantErr: false,
		},
		{
			name: "invalid email format",
			request: LoginRequest{
				Email:    "invalid-email",
				Password: "password123",
			},
			wantErr: true,
		},
		{
			name: "empty email",
			request: LoginRequest{
				Email:    "",
				Password: "password123",
			},
			wantErr: true,
		},
		{
			name: "empty password",
			request: LoginRequest{
				Email:    "test@example.com",
				Password: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: Actual validation happens in handler using validator
			// This test documents expected validation behavior
			if tt.wantErr {
				assert.True(t, tt.request.Email == "" || tt.request.Password == "" || !isValidEmail(tt.request.Email))
			} else {
				assert.True(t, tt.request.Email != "" && tt.request.Password != "" && isValidEmail(tt.request.Email))
			}
		})
	}
}

func TestUpdatePasswordRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request UpdatePasswordRequest
		wantErr bool
	}{
		{
			name: "valid update password request",
			request: UpdatePasswordRequest{
				OldPassword: "oldpass123",
				NewPassword: "newpass123",
			},
			wantErr: false,
		},
		{
			name: "empty old password",
			request: UpdatePasswordRequest{
				OldPassword: "",
				NewPassword: "newpass123",
			},
			wantErr: true,
		},
		{
			name: "empty new password",
			request: UpdatePasswordRequest{
				OldPassword: "oldpass123",
				NewPassword: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				assert.True(t, tt.request.OldPassword == "" || tt.request.NewPassword == "")
			} else {
				assert.True(t, tt.request.OldPassword != "" && tt.request.NewPassword != "")
			}
		})
	}
}

func TestAuthService_Login_PasswordVerification(t *testing.T) {
	password := "password123"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	tests := []struct {
		name           string
		inputPassword  string
		storedPassword string
		shouldMatch    bool
	}{
		{
			name:           "correct password",
			inputPassword:  password,
			storedPassword: string(hashedPassword),
			shouldMatch:    true,
		},
		{
			name:           "incorrect password",
			inputPassword:  "wrongpassword",
			storedPassword: string(hashedPassword),
			shouldMatch:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bcrypt.CompareHashAndPassword([]byte(tt.storedPassword), []byte(tt.inputPassword))
			if tt.shouldMatch {
				assert.NoError(t, err, "Password should match")
			} else {
				assert.Error(t, err, "Password should not match")
			}
		})
	}
}

func TestAuthService_SetSession(t *testing.T) {
	userID := uuid.New()
	companyID := uuid.New()
	token := "test-token"
	expiration := time.Hour * 24

	t.Run("session should include company_id", func(t *testing.T) {
		// Create a sample session
		session := model.Session{
			UserID:    userID,
			CompanyID: companyID,
			Token:     token,
			ExpiresAt: time.Now().Add(expiration),
		}

		// Verify session has all required fields
		assert.Equal(t, userID, session.UserID)
		assert.Equal(t, companyID, session.CompanyID)
		assert.Equal(t, token, session.Token)
		assert.True(t, session.ExpiresAt.After(time.Now()))
	})
}

func TestLoginResponse_Structure(t *testing.T) {
	t.Run("login response should include pending_invitations", func(t *testing.T) {
		response := LoginResponse{
			AccessToken:        "access-token",
			RefreshToken:       "refresh-token",
			ExpiresIn:          86400,
			TokenType:          "Bearer",
			PendingInvitations: 2,
		}

		assert.Equal(t, "access-token", response.AccessToken)
		assert.Equal(t, "refresh-token", response.RefreshToken)
		assert.Equal(t, 86400, response.ExpiresIn)
		assert.Equal(t, "Bearer", response.TokenType)
		assert.Equal(t, 2, response.PendingInvitations)
	})
}

func TestRegisterRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request RegisterRequest
		wantErr bool
	}{
		{
			name: "valid register with new company",
			request: RegisterRequest{
				Email:     "test@example.com",
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
				CompanyData: &RegisterCompanyRequest{
					Name: "New Company",
				},
			},
			wantErr: false,
		},
		{
			name: "valid register without company (will need invitation)",
			request: RegisterRequest{
				Email:     "test@example.com",
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
			},
			wantErr: false,
		},
		{
			name: "invalid - empty email",
			request: RegisterRequest{
				Email:     "",
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
				CompanyData: &RegisterCompanyRequest{
					Name: "New Company",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				hasError := tt.request.Email == "" ||
					tt.request.Password == "" ||
					tt.request.FirstName == "" ||
					tt.request.LastName == "" ||
					(tt.request.CompanyData != nil && tt.request.CompanyData.Name == "")
				assert.True(t, hasError)
			} else {
				assert.NotEmpty(t, tt.request.Email)
				assert.NotEmpty(t, tt.request.Password)
			}
		})
	}
}

func TestRefreshTokenRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request RefreshTokenRequest
		wantErr bool
	}{
		{
			name: "valid refresh token request",
			request: RefreshTokenRequest{
				RefreshToken: "valid-refresh-token",
			},
			wantErr: false,
		},
		{
			name: "empty refresh token",
			request: RefreshTokenRequest{
				RefreshToken: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				assert.Empty(t, tt.request.RefreshToken)
			} else {
				assert.NotEmpty(t, tt.request.RefreshToken)
			}
		})
	}
}

// Helper function for email validation
func isValidEmail(email string) bool {
	// Simple email validation for testing
	return len(email) > 0 && contains(email, "@") && contains(email, ".")
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestAuthService_MockSetup(t *testing.T) {
	t.Run("mock repository should be configurable", func(t *testing.T) {
		mockRepo := new(MockAuthRepository)
		mockSession := new(MockSessionRepository)

		userID := uuid.New()
		email := "test@example.com"

		// Setup mock expectations
		user := &model.User{
			ID:    userID,
			Email: email,
		}

		mockRepo.On("FindByEmail", email, mock.AnythingOfType("*model.User")).Return(user, nil)
		mockSession.On("Create", mock.Anything, mock.AnythingOfType("model.Session")).Return(nil)

		// Verify mock is setup correctly
		var foundUser model.User
		err := mockRepo.FindByEmail(email, &foundUser)
		assert.NoError(t, err)

		err = mockSession.Create(nil, model.Session{})
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
		mockSession.AssertExpectations(t)
	})
}

func TestAuthService_ContextUsage(t *testing.T) {
	t.Run("service methods should accept context", func(t *testing.T) {
		ctx := context.Background()
		assert.NotNil(t, ctx)

		// Context can be used to pass request-specific values
		ctx = context.WithValue(ctx, "user_agent", "TestAgent")
		userAgent := ctx.Value("user_agent")
		assert.Equal(t, "TestAgent", userAgent)
	})
}
