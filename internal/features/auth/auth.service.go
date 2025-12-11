package auth

import (
	"StockManagementServer/internal/config"
	companyFeature "StockManagementServer/internal/features/company"
	companyInvitationFeature "StockManagementServer/internal/features/company_invitation"
	roleFeature "StockManagementServer/internal/features/role"
	session "StockManagementServer/internal/features/session"
	userCompanyFeature "StockManagementServer/internal/features/user_company"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	repository        IRepository
	sessionRepository session.IRepository
	encryptionCfg     config.Encryption
	cache             *config.Cache
}

func NewAuthService() IService {
	return &AuthService{
		NewAuthRepository(),
		session.NewSessionRepository(),
		config.GetEncryption(),
		config.GetCacheClient(),
	}
}

func (service *AuthService) generateToken(user *model.User, userCompany *model.UserCompany, tokenType string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":       user.ID.String(),
		"email":         user.Email,
		"is_superadmin": user.IsSuperadmin,
		"exp":           time.Now().Add(time.Hour * 24).Unix(), // 24 hour expiration
		"iat":           time.Now().Unix(),
	}

	// Add role and company info if userCompany is provided
	if userCompany != nil {
		claims["company_id"] = userCompany.CompanyID.String()
		claims["role_id"] = userCompany.RoleID.String()

		// Always try to get role_name and company_name
		roleName := ""
		companyName := ""

		// Try to get from preloaded data first
		if userCompany.Role != nil {
			roleName = userCompany.Role.Name
		}
		if userCompany.Company != nil {
			companyName = userCompany.Company.Name
		}

		// If not loaded, load from database
		db := config.GetDBConnection()
		if roleName == "" {
			var role model.Role
			if err := db.First(&role, "id = ?", userCompany.RoleID).Error; err == nil {
				roleName = role.Name
			}
		}
		if companyName == "" {
			var company model.Company
			if err := db.First(&company, "id = ?", userCompany.CompanyID).Error; err == nil {
				companyName = company.Name
			}
		}

		// Add to claims only if we have the values
		if roleName != "" {
			claims["role_name"] = roleName
		}
		if companyName != "" {
			claims["company_name"] = companyName
		}
	}

	if tokenType == "refresh" {
		claims["exp"] = time.Now().Add(time.Hour * 24 * 3).Unix() // 3 day expiration
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	if tokenType == "refresh" {
		return token.SignedString([]byte(service.encryptionCfg.JwtSecretRefreshKey))
	}
	return token.SignedString([]byte(service.encryptionCfg.JwtSecretKey))
}

func (service *AuthService) Register(request *RegisterRequest) (*RegisterResponse, error) {
	// Validate password strength
	if err := helper.ValidateStrongPassword(request.Password); err != nil {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	// Check if email already exists
	user := &model.User{}
	if err := service.repository.FindByEmail(request.Email, user); err != nil {
		return nil, err
	}
	if user.Email != "" {
		return nil, errors.New("user already exists")
	}

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return nil, errors.New("failed to begin transaction")
	}

	var companyID uuid.UUID
	var roleID uuid.UUID

	// If CompanyData is provided, create new company and assign user as Admin
	if request.CompanyData != nil {
		companyService := companyFeature.NewCompanyService()
		companyResponse, err := companyService.Store(&companyFeature.CreateCompanyRequest{
			Name: request.CompanyData.Name,
		})
		if err != nil {
			helper.Rollback(tx)
			return nil, err
		}

		parsedCompanyID, err := uuid.Parse(companyResponse.ID)
		if err != nil {
			helper.Exception(err)
			helper.Rollback(tx)
			return nil, err
		}
		companyID = parsedCompanyID

		// Seed default roles for the new company
		if err := roleFeature.SeedRolesForCompany(companyID); err != nil {
			helper.Rollback(tx)
			return nil, err
		}

		// Get global Admin role (roles are now global, not per company)
		roleRepository := roleFeature.NewRoleRepository()
		adminRole := &model.Role{}
		if err := roleRepository.FindByName("Admin", adminRole); err != nil {
			// If Admin role doesn't exist, seed global roles first
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := roleFeature.SeedGlobalRoles(); err != nil {
					helper.Rollback(tx)
					return nil, err
				}
				// Try again after seeding
				if err := roleRepository.FindByName("Admin", adminRole); err != nil {
					helper.Rollback(tx)
					return nil, err
				}
			} else {
				helper.Rollback(tx)
				return nil, err
			}
		}
		roleID = adminRole.ID
	}
	// If CompanyData is nil, user will be created without company
	// They need to be invited to a company first

	// Create user (with or without company)
	user = &model.User{
		Email:     request.Email,
		Password:  string(hashedPassword),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		RoleID:    roleID,    // Will be uuid.Nil if no company
		CompanyID: companyID, // Will be uuid.Nil if no company
	}

	// Save user to repository
	if err := service.repository.Create(tx, user); err != nil {
		helper.Exception(err)
		helper.Rollback(tx)
		return nil, err
	}

	// Only create user_company entry if company was created
	if companyID != uuid.Nil {
		userCompany := &model.UserCompany{
			UserID:    user.ID,
			CompanyID: companyID,
			RoleID:    roleID,
			IsDefault: true, // First company is always default
		}
		db := config.GetDBConnection()
		if err := db.Create(userCompany).Error; err != nil {
			helper.Exception(err)
			helper.Rollback(tx)
			return nil, errors.New("failed to create user company membership")
		}
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return nil, err
	}

	// Check for pending invitations for this email
	ctx := context.Background()
	invitationRepo := companyInvitationFeature.NewCompanyInvitationRepository()
	pendingInvitations, err := invitationRepo.FindPendingByEmail(ctx, user.Email)
	if err == nil && len(pendingInvitations) > 0 {
		// Log that user has pending invitations (they can accept them later)
		fmt.Printf("User %s has %d pending invitation(s)\n", user.Email, len(pendingInvitations))
	}

	response := &RegisterResponse{
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}

	return response, nil
}

func (service *AuthService) UpdatePassword(userID uuid.UUID, request *UpdatePasswordRequest) error {
	user := &model.User{}
	preload := false
	if err := service.repository.FindById(userID, user, preload); err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.OldPassword)); err != nil {
		return errors.New("old password is incorrect")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		helper.Exception(err)
		return err
	}

	user.Password = string(hashedPassword)

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return errors.New("failed to begin transaction")
	}

	if err := service.repository.Update(tx, userID, user); err != nil {
		helper.Exception(err)
		return err
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (service *AuthService) RefreshToken(ctx context.Context, request *RefreshTokenRequest) (*LoginResponse, error) {
	// Verify the refresh token
	token, err := jwt.Parse(request.RefreshToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(service.encryptionCfg.JwtSecretRefreshKey), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return nil, errors.New("user_id not found in token")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	// Get user from database
	user := &model.User{}
	if err := service.repository.FindById(userID, user, false); err != nil {
		return nil, err
	}

	// Superadmin: no company required
	var defaultCompany *model.UserCompany
	if !user.IsSuperadmin {
		userCompanyRepo := userCompanyFeature.NewUserCompanyRepository()
		defaultCompany, err := userCompanyRepo.FindDefaultByUser(ctx, user.ID)
		if err != nil {
			// If no default company found, try to get first company
			userCompanies, err := userCompanyRepo.FindByUser(ctx, user.ID)
			if err != nil || len(userCompanies) == 0 {
				return nil, errors.New("user is not associated with any company")
			}
			defaultCompany = &userCompanies[0]
		}

		// Load role and company info for token (ensure all details are loaded)
		db := config.GetDBConnection()
		if defaultCompany.Role == nil || defaultCompany.Company == nil {
			if err := db.Preload("Role").Preload("Role.Permissions").Preload("Company").First(defaultCompany, "id = ?", defaultCompany.ID).Error; err != nil {
				return nil, errors.New("failed to load role or company info")
			}
		}
	}

	// Generate new access token
	accessToken, err := service.generateToken(user, defaultCompany, "access")
	if err != nil {
		return nil, err
	}

	// Generate new refresh token
	refreshToken, err := service.generateToken(user, defaultCompany, "refresh")
	if err != nil {
		return nil, err
	}

	// Store the token in session with company_id (uuid.Nil for superadmin)
	companyID := uuid.Nil
	if defaultCompany != nil {
		companyID = defaultCompany.CompanyID
	}
	err = service.SetSession(ctx, user.ID, companyID, accessToken, time.Hour*24)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    86400, // 24 hours in seconds
		TokenType:    "Bearer",
	}, nil
}

func (service *AuthService) Login(ctx context.Context, request *LoginRequest) (*LoginResponse, error) {
	user := &model.User{}
	if err := service.repository.FindByEmail(request.Email, user); err != nil {
		return nil, err
	}
	if user.Email == "" {
		return nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Superadmin: no company required
	var defaultCompany *model.UserCompany
	var err error
	if !user.IsSuperadmin {
		// Get user's default company with role and company info
		userCompanyRepo := userCompanyFeature.NewUserCompanyRepository()
		defaultCompany, err = userCompanyRepo.FindDefaultByUser(ctx, user.ID)
		if err != nil {
			// If no default company found, try to get first company
			userCompanies, err := userCompanyRepo.FindByUser(ctx, user.ID)
			if err != nil || len(userCompanies) == 0 {
				// Check if user has pending invitations
				invitationRepo := companyInvitationFeature.NewCompanyInvitationRepository()
				pendingInvitations, _ := invitationRepo.FindPendingByEmail(ctx, user.Email)
				if len(pendingInvitations) > 0 {
					return nil, errors.New("you need to accept a company invitation first. Please check your invitations")
				}
				return nil, errors.New("you are not associated with any company. Please wait for an invitation or create a company")
			}
			// Set first company as default if no default exists
			defaultCompany = &userCompanies[0]
			// Ensure Role and Company are loaded
			if defaultCompany.Role == nil || defaultCompany.Company == nil {
				db := config.GetDBConnection()
				if err := db.Preload("Role").Preload("Company").First(defaultCompany, "id = ?", defaultCompany.ID).Error; err != nil {
					return nil, errors.New("failed to load role or company info")
				}
			}
			if err := userCompanyRepo.SetDefault(ctx, user.ID, defaultCompany.CompanyID); err != nil {
				// Log error but continue - company is still valid
				helper.Exception(err)
			}
		}

		// Load role and company info for token (ensure all details are loaded)
		// Always reload to ensure Role and Company are loaded with fresh data
		db := config.GetDBConnection()
		// Create a fresh UserCompany object to avoid pointer issues
		var freshUserCompany model.UserCompany
		if err := db.Preload("Role").Preload("Role.Permissions").Preload("Company").
			Where("id = ?", defaultCompany.ID).
			First(&freshUserCompany).Error; err != nil {
			return nil, fmt.Errorf("failed to load role or company info: %v", err)
		}
		// Verify Role and Company are loaded
		if freshUserCompany.Role == nil {
			return nil, errors.New("role is nil after reload")
		}
		if freshUserCompany.Company == nil {
			return nil, errors.New("company is nil after reload")
		}
		// Update defaultCompany pointer to point to fresh data
		defaultCompany = &freshUserCompany
	}

	// Generate tokens (nil userCompany for superadmin)
	// At this point, defaultCompany should have Role and Company loaded for non-superadmin users
	// Validate defaultCompany before generating token
	if !user.IsSuperadmin {
		if defaultCompany == nil {
			return nil, errors.New("defaultCompany is nil for non-superadmin user")
		}
		if defaultCompany.CompanyID == (uuid.UUID{}) {
			return nil, errors.New("defaultCompany.CompanyID is empty")
		}
		if defaultCompany.RoleID == (uuid.UUID{}) {
			return nil, errors.New("defaultCompany.RoleID is empty")
		}
		// Always reload to ensure fresh data before token generation
		db := config.GetDBConnection()
		if err := db.Preload("Role").Preload("Company").First(defaultCompany, "id = ?", defaultCompany.ID).Error; err != nil {
			return nil, fmt.Errorf("failed to load role or company before token generation: %v", err)
		}
		// Final validation
		if defaultCompany.Role == nil {
			return nil, errors.New("role is nil after final reload")
		}
		if defaultCompany.Company == nil {
			return nil, errors.New("company is nil after final reload")
		}
	}
	accessToken, err := service.generateToken(user, defaultCompany, "access")
	if err != nil {
		return nil, err
	}
	refreshToken, err := service.generateToken(user, defaultCompany, "refresh")
	if err != nil {
		return nil, err
	}

	// Store the token in session with company_id (uuid.Nil for superadmin)
	companyID := uuid.Nil
	if defaultCompany != nil {
		companyID = defaultCompany.CompanyID
	}
	err = service.SetSession(ctx, user.ID, companyID, accessToken, time.Hour*24)
	if err != nil {
		return nil, err
	}

	// Get pending invitations count (superadmin: 0)
	pendingInvitations := 0
	if !user.IsSuperadmin {
		invitationRepo := companyInvitationFeature.NewCompanyInvitationRepository()
		if pending, err := invitationRepo.FindPendingByEmail(ctx, user.Email); err == nil {
			pendingInvitations = len(pending)
		}
	}

	return &LoginResponse{
		AccessToken:        accessToken,
		RefreshToken:       refreshToken,
		ExpiresIn:          86400, // 24 hours in seconds
		TokenType:          "Bearer",
		PendingInvitations: pendingInvitations,
	}, nil
}

func (service *AuthService) SetSession(ctx context.Context, userID uuid.UUID, companyID uuid.UUID, token string, expiration time.Duration) error {
	session := model.Session{
		UserID:    userID,
		CompanyID: companyID,
		Token:     token,
		ExpiresAt: time.Now().Add(expiration),
	}

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return errors.New("failed to begin transaction")
	}

	if err := service.sessionRepository.Create(tx, session); err != nil {
		helper.Exception(err)
		return err
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (service *AuthService) GetSession(userID uuid.UUID, companyID uuid.UUID) (*GetSessionResponse, error) {
	user := &model.User{}
	preload := false // Don't preload deprecated Role/Company from users table
	if err := service.repository.FindById(userID, user, preload); err != nil {
		helper.Exception(err)
		return nil, err
	}

	var currentCompany *model.Company
	var userCompany model.UserCompany

	// For non-superadmin users, load role from user_companies
	if !user.IsSuperadmin {
		db := config.GetDBConnection()

		// Try to load from provided companyID first
		if companyID != (uuid.UUID{}) {
			if err := db.Where("user_id = ? AND company_id = ? AND deleted_at IS NULL", userID, companyID).
				Preload("Role").
				Preload("Role.Permissions").
				Preload("Company").
				First(&userCompany).Error; err == nil {
				if userCompany.Role != nil {
					// Assign role to user for response
					user.Role = userCompany.Role
					user.RoleID = userCompany.RoleID
				}
				if userCompany.Company != nil {
					currentCompany = userCompany.Company
				}
			}
		}

		// If currentCompany or role still not loaded, try to get default company
		if currentCompany == nil || user.Role == nil {
			userCompanyRepo := userCompanyFeature.NewUserCompanyRepository()
			defaultCompany, err := userCompanyRepo.FindDefaultByUser(context.Background(), userID)
			if err == nil && defaultCompany != nil {
				if user.Role == nil && defaultCompany.Role != nil {
					// Use role from default company (already preloaded)
					user.Role = defaultCompany.Role
					user.RoleID = defaultCompany.RoleID
				}
				if currentCompany == nil && defaultCompany.Company != nil {
					// Use company from default company (already preloaded)
					currentCompany = defaultCompany.Company
				}
			}
		}

		// If still no currentCompany or role, try to get first available company
		if currentCompany == nil || user.Role == nil {
			userCompanies, err := userCompanyFeature.NewUserCompanyRepository().FindByUser(context.Background(), userID)
			if err == nil && len(userCompanies) > 0 {
				if user.Role == nil && userCompanies[0].Role != nil {
					// Use role from first company (already preloaded)
					user.Role = userCompanies[0].Role
					user.RoleID = userCompanies[0].RoleID
				}
				if currentCompany == nil && userCompanies[0].Company != nil {
					// Use company from first company (already preloaded)
					currentCompany = userCompanies[0].Company
				}
			}
		}
	}

	return NewGetSessionResponse(user, []*SessionResponse{}, currentCompany), nil
}
