package auth

import (
	"StockManagementServer/internal/config"
	companyFeature "StockManagementServer/internal/features/company"
	roleFeature "StockManagementServer/internal/features/role"
	session "StockManagementServer/internal/features/session"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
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

func (service *AuthService) generateToken(user *model.User, tokenType string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"role_id": user.RoleID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 24 hour expiration
		"iat":     time.Now().Unix(),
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
	companyID := request.CompanyID
	roleID := request.RoleID
	roleRepository := roleFeature.NewRoleRepository()

	if companyID == uuid.Nil {
		if request.CompanyData == nil {
			return nil, errors.New("company information is required")
		}

		companyService := companyFeature.NewCompanyService()
		companyResponse, err := companyService.Store(&companyFeature.CreateCompanyRequest{
			Name: request.CompanyData.Name,
		})
		if err != nil {
			return nil, err
		}

		parsedCompanyID, err := uuid.Parse(companyResponse.ID)
		if err != nil {
			helper.Exception(err)
			return nil, err
		}
		companyID = parsedCompanyID

		if err := roleFeature.SeedRolesForCompany(companyID); err != nil {
			return nil, err
		}

		ownerRole := &model.Role{}
		if err := roleRepository.FindByNameAndCompany("Owner", companyID, ownerRole); err != nil {
			return nil, err
		}
		roleID = ownerRole.ID
	} else {
		if roleID == uuid.Nil {
			return nil, errors.New("role_id is required for existing companies")
		}

		existingRole := &model.Role{}
		if err := roleRepository.FindById(roleID, existingRole); err != nil {
			return nil, err
		}

		if existingRole.CompanyID != companyID {
			return nil, errors.New("role does not belong to the selected company")
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	// First, create an empty user for checking if email exists
	user := &model.User{}
	if err := service.repository.FindByEmail(request.Email, user); err != nil {
		return nil, err
	}
	if user.Email != "" {
		return nil, errors.New("user already exists")
	}

	// Now create a new user with the data from request
	user = &model.User{
		Email:     request.Email,
		Password:  string(hashedPassword),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		RoleID:    roleID,
		CompanyID: companyID,
	}

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return nil, errors.New("failed to begin transaction")
	}

	// save to repository
	if err := service.repository.Create(tx, user); err != nil {
		helper.Exception(err)
		return nil, err
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return nil, err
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

	// Generate new access token
	accessToken, err := service.generateToken(user, "access")
	if err != nil {
		return nil, err
	}

	// Generate new refresh token
	refreshToken, err := service.generateToken(user, "refresh")
	if err != nil {
		return nil, err
	}

	// Store the token in session
	err = service.SetSession(ctx, user.ID, accessToken, time.Hour*24)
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

	// Generate access token
	accessToken, err := service.generateToken(user, "access")
	if err != nil {
		return nil, err
	}

	// Generate refresh token
	refreshToken, err := service.generateToken(user, "refresh")
	if err != nil {
		return nil, err
	}

	// Store the token in session
	err = service.SetSession(ctx, user.ID, accessToken, time.Hour*24)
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

func (service *AuthService) SetSession(ctx context.Context, userID uuid.UUID, token string, expiration time.Duration) error {
	session := model.Session{
		UserID:    userID,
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

func (service *AuthService) GetSession(userID uuid.UUID) (*GetSessionResponse, error) {
	user := &model.User{}
	preload := true
	if err := service.repository.FindById(userID, user, preload); err != nil {
		helper.Exception(err)
		return nil, err
	}

	return NewGetSessionResponse(user, []*SessionResponse{}), nil
}
