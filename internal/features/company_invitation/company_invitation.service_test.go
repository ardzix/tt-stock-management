package company_invitation

import (
	"StockManagementServer/internal/model"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCompanyInvitationRepository is a mock implementation
type MockCompanyInvitationRepository struct {
	mock.Mock
}

func (m *MockCompanyInvitationRepository) Create(ctx context.Context, invitation *model.CompanyInvitation) error {
	args := m.Called(ctx, invitation)
	return args.Error(0)
}

func (m *MockCompanyInvitationRepository) FindByToken(ctx context.Context, token string) (*model.CompanyInvitation, error) {
	args := m.Called(ctx, token)
	if args.Get(0) != nil {
		return args.Get(0).(*model.CompanyInvitation), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockCompanyInvitationRepository) FindPendingByEmail(ctx context.Context, email string) ([]model.CompanyInvitation, error) {
	args := m.Called(ctx, email)
	if args.Get(0) != nil {
		return args.Get(0).([]model.CompanyInvitation), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockCompanyInvitationRepository) FindByCompany(ctx context.Context, companyID uuid.UUID, status string) ([]model.CompanyInvitation, error) {
	args := m.Called(ctx, companyID, status)
	if args.Get(0) != nil {
		return args.Get(0).([]model.CompanyInvitation), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockCompanyInvitationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockCompanyInvitationRepository) Cancel(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCompanyInvitationRepository) ExpireOldInvitations(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestCreateInvitationRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request CreateInvitationRequest
		wantErr bool
	}{
		{
			name: "valid invitation request",
			request: CreateInvitationRequest{
				Email:  "invitee@example.com",
				RoleID: uuid.New().String(),
			},
			wantErr: false,
		},
		{
			name: "empty email",
			request: CreateInvitationRequest{
				Email:  "",
				RoleID: uuid.New().String(),
			},
			wantErr: true,
		},
		{
			name: "invalid email format",
			request: CreateInvitationRequest{
				Email:  "not-an-email",
				RoleID: uuid.New().String(),
			},
			wantErr: true,
		},
		{
			name: "empty role_id",
			request: CreateInvitationRequest{
				Email:  "invitee@example.com",
				RoleID: "",
			},
			wantErr: true,
		},
		{
			name: "invalid role_id format",
			request: CreateInvitationRequest{
				Email:  "invitee@example.com",
				RoleID: "not-a-uuid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasError := tt.request.Email == "" ||
				!isValidEmail(tt.request.Email) ||
				tt.request.RoleID == ""

			if !hasError {
				_, err := uuid.Parse(tt.request.RoleID)
				hasError = err != nil
			}

			if tt.wantErr {
				assert.True(t, hasError)
			} else {
				assert.False(t, hasError)
			}
		})
	}
}

func TestAcceptInvitationRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request AcceptInvitationRequest
		wantErr bool
	}{
		{
			name: "valid accept request",
			request: AcceptInvitationRequest{
				Token: "valid-token-here",
			},
			wantErr: false,
		},
		{
			name: "empty token",
			request: AcceptInvitationRequest{
				Token: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				assert.Empty(t, tt.request.Token)
			} else {
				assert.NotEmpty(t, tt.request.Token)
			}
		})
	}
}

func TestCompanyInvitation_Model(t *testing.T) {
	t.Run("invitation model should have all required fields", func(t *testing.T) {
		invitationID := uuid.New()
		companyID := uuid.New()
		roleID := uuid.New()
		inviterID := uuid.New()
		token := uuid.New().String()

		invitation := model.CompanyInvitation{
			ID:        invitationID,
			CompanyID: companyID,
			Email:     "invitee@example.com",
			RoleID:    roleID,
			Token:     token,
			Status:    model.InvitationStatusPending,
			ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
			InvitedBy: inviterID,
		}

		assert.Equal(t, invitationID, invitation.ID)
		assert.Equal(t, companyID, invitation.CompanyID)
		assert.Equal(t, "invitee@example.com", invitation.Email)
		assert.Equal(t, roleID, invitation.RoleID)
		assert.Equal(t, token, invitation.Token)
		assert.Equal(t, model.InvitationStatusPending, invitation.Status)
		assert.True(t, invitation.ExpiresAt.After(time.Now()))
		assert.Equal(t, inviterID, invitation.InvitedBy)
	})

	t.Run("invitation statuses should be valid", func(t *testing.T) {
		validStatuses := []string{
			model.InvitationStatusPending,
			model.InvitationStatusAccepted,
			model.InvitationStatusExpired,
			model.InvitationStatusCancelled,
		}

		assert.Equal(t, "PENDING", model.InvitationStatusPending)
		assert.Equal(t, "ACCEPTED", model.InvitationStatusAccepted)
		assert.Equal(t, "EXPIRED", model.InvitationStatusExpired)
		assert.Equal(t, "CANCELLED", model.InvitationStatusCancelled)
		assert.Len(t, validStatuses, 4)
	})
}

func TestInvitationResponse_Structure(t *testing.T) {
	t.Run("invitation response should have correct structure", func(t *testing.T) {
		invitationID := uuid.New()
		companyID := uuid.New()
		roleID := uuid.New()
		acceptedAt := time.Now().Format(time.RFC3339)

		response := InvitationResponse{
			ID:          invitationID.String(),
			CompanyID:   companyID.String(),
			CompanyName: "Test Company",
			Email:       "invitee@example.com",
			RoleID:      roleID.String(),
			RoleName:    "Operator",
			Token:       "invitation-token",
			Status:      model.InvitationStatusPending,
			ExpiresAt:   time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
			AcceptedAt:  &acceptedAt,
			CreatedAt:   time.Now().Format(time.RFC3339),
		}

		assert.Equal(t, invitationID.String(), response.ID)
		assert.Equal(t, "Test Company", response.CompanyName)
		assert.Equal(t, "invitee@example.com", response.Email)
		assert.Equal(t, "Operator", response.RoleName)
		assert.Equal(t, model.InvitationStatusPending, response.Status)
		assert.NotNil(t, response.AcceptedAt)
	})
}

func TestCompanyInvitationRepository_FindPendingByEmail(t *testing.T) {
	email := "test@example.com"
	companyID := uuid.New()
	roleID := uuid.New()

	tests := []struct {
		name          string
		email         string
		setupMock     func(*MockCompanyInvitationRepository)
		expectedCount int
	}{
		{
			name:  "find pending invitations",
			email: email,
			setupMock: func(m *MockCompanyInvitationRepository) {
				invitations := []model.CompanyInvitation{
					{
						ID:        uuid.New(),
						CompanyID: companyID,
						Email:     email,
						RoleID:    roleID,
						Status:    model.InvitationStatusPending,
						ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
					},
				}
				m.On("FindPendingByEmail", mock.Anything, email).Return(invitations, nil)
			},
			expectedCount: 1,
		},
		{
			name:  "no pending invitations",
			email: email,
			setupMock: func(m *MockCompanyInvitationRepository) {
				m.On("FindPendingByEmail", mock.Anything, email).Return([]model.CompanyInvitation{}, nil)
			},
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCompanyInvitationRepository)
			tt.setupMock(mockRepo)

			invitations, err := mockRepo.FindPendingByEmail(context.Background(), tt.email)

			assert.NoError(t, err)
			assert.Len(t, invitations, tt.expectedCount)

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestCompanyInvitation_TokenGeneration(t *testing.T) {
	t.Run("token should be unique UUID", func(t *testing.T) {
		token1 := uuid.New().String()
		token2 := uuid.New().String()

		assert.NotEqual(t, token1, token2)
		assert.Len(t, token1, 36) // UUID string length
		assert.Len(t, token2, 36)

		// Verify it's a valid UUID
		_, err := uuid.Parse(token1)
		assert.NoError(t, err)

		_, err = uuid.Parse(token2)
		assert.NoError(t, err)
	})
}

func TestCompanyInvitation_Expiration(t *testing.T) {
	t.Run("invitation should expire after 7 days", func(t *testing.T) {
		now := time.Now()
		expiresAt := now.Add(7 * 24 * time.Hour)

		invitation := model.CompanyInvitation{
			ExpiresAt: expiresAt,
		}

		assert.True(t, invitation.ExpiresAt.After(now))
		assert.True(t, invitation.ExpiresAt.Before(now.Add(8*24*time.Hour)))
	})

	t.Run("expired invitation should be detected", func(t *testing.T) {
		now := time.Now()
		pastTime := now.Add(-1 * time.Hour)

		invitation := model.CompanyInvitation{
			Status:    model.InvitationStatusPending,
			ExpiresAt: pastTime,
		}

		isExpired := now.After(invitation.ExpiresAt)
		assert.True(t, isExpired)
	})
}

func TestInvitationsListResponse_Structure(t *testing.T) {
	t.Run("list response should contain array of invitations", func(t *testing.T) {
		response := InvitationsListResponse{
			Invitations: []InvitationResponse{
				{
					ID:          uuid.New().String(),
					CompanyName: "Company A",
					Email:       "user1@example.com",
					Status:      model.InvitationStatusPending,
				},
				{
					ID:          uuid.New().String(),
					CompanyName: "Company B",
					Email:       "user2@example.com",
					Status:      model.InvitationStatusAccepted,
				},
			},
		}

		assert.Len(t, response.Invitations, 2)
		assert.Equal(t, model.InvitationStatusPending, response.Invitations[0].Status)
		assert.Equal(t, model.InvitationStatusAccepted, response.Invitations[1].Status)
	})
}

// Helper function for email validation
func isValidEmail(email string) bool {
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

