package user

import (
	"StockManagementServer/internal/config"
	userCompanyFeature "StockManagementServer/internal/features/user_company"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"
	"time"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repository        IRepository
	userCompanyRepo   *userCompanyFeature.UserCompanyRepository
	cfg               config.App
}

func (service *UserService) Index(request *helper.PaginationRequest, companyID uuid.UUID) (*helper.IndexResponse, error) {
	// Use repository here
	dtRequest := dt.Request{
		Page:          request.Page,
		PageSize:      request.PageSize,
		SearchColumns: request.SearchColumns,
		SearchValue:   request.SearchValue,
		FilterColumns: request.FilterColumns,
		FilterValue:   request.FilterValue,
		Sort:          request.Sort,
		Order:         request.Order,
	}
	paginated, err := service.repository.GetPaginated(&dtRequest, companyID)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	result := make([]*UserResponse, 0)
	for _, user := range paginated.Records {
		// Load role from user_companies for this company
		userResponse := NewUserResponse(&user)
		// Find role from UserCompanies
		for _, uc := range user.UserCompanies {
			if uc.CompanyID == companyID && uc.Role != nil {
				userResponse.Role = &Role{
					ID:   uc.Role.ID,
					Name: uc.Role.Name,
				}
				break
			}
		}
		result = append(result, userResponse)
	}

	return &helper.IndexResponse{
		List: result,
		Pagination: &helper.PaginationResponse{
			TotalCount: paginated.TotalCount,
			TotalPages: paginated.TotalPages,
			Page:       paginated.Page,
			PageSize:   paginated.PageSize,
		},
	}, nil
}

func (service *UserService) Store(request *CreateUserRequest, companyID uuid.UUID) (*UserResponse, error) {
	// Validate and parse role_id
	if request.RoleID == "" {
		return nil, helper.NewCustomError(400, "role_id is required")
	}
	roleID, err := uuid.Parse(request.RoleID)
	if err != nil {
		return nil, helper.NewCustomError(400, "Invalid role_id format")
	}

	// Validate role exists (roles are now global, not per company)
	roleRepo := config.GetDBConnection()
	var role model.Role
	if err := roleRepo.Where("id = ? AND company_id IS NULL", roleID).First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, helper.NewCustomError(400, "Role not found")
		}
		helper.Exception(err)
		return nil, helper.NewCustomError(500, "Failed to validate role")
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
		// User exists, check if already has access to this company
		hasAccess, err := service.repository.HasAccessToCompany(context.Background(), user.ID, companyID)
		if err != nil {
			helper.Exception(err)
			return nil, helper.NewCustomError(500, "Failed to check user access")
		}
		if hasAccess {
			return nil, helper.NewCustomError(400, "User already has access to this company")
		}
		// User exists but doesn't have access to this company, add them
		userCompany := &model.UserCompany{
			UserID:    user.ID,
			CompanyID: companyID,
			RoleID:    roleID,
			IsDefault: false, // Not default, user must switch manually
		}
		if err := service.userCompanyRepo.Create(context.Background(), userCompany); err != nil {
			helper.Exception(err)
			return nil, helper.NewCustomError(500, "Failed to add user to company")
		}
		
		// Load role for response
		roleRepo.Preload("Role").First(userCompany, "id = ?", userCompany.ID)
		
		response := &UserResponse{
			ID:        user.ID.String(),
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			CreatedAt: user.CreatedAt.Format(time.DateTime),
		}
		if userCompany.Role != nil {
			response.Role = &Role{
				ID:   userCompany.Role.ID,
				Name: userCompany.Role.Name,
			}
		}
		return response, nil
	}

	// Create new user
	// Note: RoleID and CompanyID are deprecated, we use user_companies table instead
	user = &model.User{
		Email:     request.Email,
		Password:  string(hashedPassword),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		RoleID:    uuid.Nil,    // Deprecated field, not used
		CompanyID: uuid.Nil,    // Deprecated field, not used
	}

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(400, "Failed to begin transaction")
	}

	// Save user - use Select to only insert specific fields to avoid foreign key constraint issues
	dbTx := tx.(*gorm.DB)
	if err := dbTx.Select("id", "email", "password", "first_name", "last_name", "is_superadmin", "created_at", "updated_at").Create(user).Error; err != nil {
		helper.Rollback(tx)
		helper.Exception(err)
		return nil, err
	}

	// Create user_company entry
	userCompany := &model.UserCompany{
		UserID:    user.ID,
		CompanyID: companyID,
		RoleID:    roleID,
		IsDefault: false, // Not default, user must switch manually
	}
	if err := tx.(*gorm.DB).Create(userCompany).Error; err != nil {
		helper.Rollback(tx)
		helper.Exception(err)
		return nil, helper.NewCustomError(500, "Failed to create user company membership")
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return nil, err
	}

	// Load role for response
	roleRepo.Preload("Role").First(userCompany, "id = ?", userCompany.ID)

	response := &UserResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		CreatedAt: user.CreatedAt.Format(time.DateTime),
	}
	if userCompany.Role != nil {
		response.Role = &Role{
			ID:   userCompany.Role.ID,
			Name: userCompany.Role.Name,
		}
	}

	return response, nil
}

func (service *UserService) Show(userID uuid.UUID, companyID uuid.UUID) (*UserResponse, error) {
	// Check if user has access to this company
	hasAccess, err := service.repository.HasAccessToCompany(context.Background(), userID, companyID)
	if err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(500, "Failed to check user access")
	}
	if !hasAccess {
		return nil, helper.NewCustomError(404, "User not found in this company")
	}

	user := &model.User{}
	if err := service.repository.FindById(userID, user); err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(404, "User not found")
	}

	// Load user_company with role for this company
	db := config.GetDBConnection()
	var userCompany model.UserCompany
	if err := db.Where("user_id = ? AND company_id = ?", userID, companyID).
		Preload("Role").
		First(&userCompany).Error; err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(500, "Failed to load user role")
	}

	response := NewUserResponse(user)
	if userCompany.Role != nil {
		response.Role = &Role{
			ID:   userCompany.Role.ID,
			Name: userCompany.Role.Name,
		}
	}

	return response, nil
}

func (service *UserService) Update(userID uuid.UUID, request *UpdateUserRequest, companyID uuid.UUID) (*UserResponse, error) {
	// Check if user has access to this company
	hasAccess, err := service.repository.HasAccessToCompany(context.Background(), userID, companyID)
	if err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(500, "Failed to check user access")
	}
	if !hasAccess {
		return nil, helper.NewCustomError(404, "User not found in this company")
	}

	user := &model.User{}
	if err := service.repository.FindById(userID, user); err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(404, "User not found")
	}

	// Check email uniqueness
	userEmail := &model.User{}
	if err := service.repository.FindByEmail(request.Email, userEmail); err != nil {
		return nil, err
	}
	if userEmail.ID != uuid.Nil && userEmail.ID != userID {
		return nil, helper.NewCustomError(400, "Email already exist")
	}

	// Update user basic info
	user = &model.User{
		Email:     request.Email,
		FirstName: request.FirstName,
		LastName:  request.LastName,
	}

	if err := service.repository.Update(userID, user); err != nil {
		helper.Exception(err)
		return nil, err
	}

	// Update role if provided
	if request.RoleID != "" {
		roleID, err := uuid.Parse(request.RoleID)
		if err != nil {
			return nil, helper.NewCustomError(400, "Invalid role_id format")
		}
		
		// Validate role exists (roles are now global, not per company)
		db := config.GetDBConnection()
		var role model.Role
		if err := db.Where("id = ? AND company_id IS NULL", roleID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, helper.NewCustomError(400, "Role not found")
			}
			helper.Exception(err)
			return nil, helper.NewCustomError(500, "Failed to validate role")
		}

		// Update user_company role
		if err := service.repository.UpdateUserCompanyRole(context.Background(), userID, companyID, roleID); err != nil {
			helper.Exception(err)
			return nil, helper.NewCustomError(500, "Failed to update user role")
		}
	}

	// Reload user with updated role
	result := NewUserResponse(user)
	db := config.GetDBConnection()
	var userCompany model.UserCompany
	if err := db.Where("user_id = ? AND company_id = ?", userID, companyID).
		Preload("Role").
		First(&userCompany).Error; err == nil && userCompany.Role != nil {
		result.Role = &Role{
			ID:   userCompany.Role.ID,
			Name: userCompany.Role.Name,
		}
	}

	return result, nil
}

func (service *UserService) Delete(userID uuid.UUID, companyID uuid.UUID) error {
	// Check if user has access to this company
	hasAccess, err := service.repository.HasAccessToCompany(context.Background(), userID, companyID)
	if err != nil {
		helper.Exception(err)
		return helper.NewCustomError(500, "Failed to check user access")
	}
	if !hasAccess {
		return helper.NewCustomError(404, "User not found in this company")
	}

	// Soft delete user_company entry (remove access to this company)
	// Don't delete the user itself, as they might have access to other companies
	if err := service.userCompanyRepo.Delete(context.Background(), userID, companyID); err != nil {
		helper.Exception(err)
		return helper.NewCustomError(500, "Failed to remove user from company")
	}

	return nil
}

func NewUserService() IService {
	return &UserService{
		repository:      NewUserRepository(),
		userCompanyRepo: userCompanyFeature.NewUserCompanyRepository(),
		cfg:             config.GetApp(),
	}
}
