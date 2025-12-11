package superadmin

import (
	"StockManagementServer/internal/config"
	roleFeature "StockManagementServer/internal/features/role"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type superadminService struct {
	repo SuperadminRepository
}

func NewSuperadminService(repo SuperadminRepository) SuperadminService {
	return &superadminService{repo: repo}
}

// User management
func (s *superadminService) ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error) {
	users, total, err := s.repo.ListAllUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	data := make([]UserSummaryResponse, 0, len(users))
	for _, u := range users {
		data = append(data, ToUserSummaryResponse(u))
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &ListUsersResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *superadminService) GetUser(ctx context.Context, id uuid.UUID) (*UserDetailResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return ToUserDetailResponse(user), nil
}

func (s *superadminService) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserDetailResponse, error) {
	// Validate password strength
	if err := helper.ValidateStrongPassword(req.Password); err != nil {
		return nil, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        req.Email,
		Password:     string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		IsSuperadmin: req.IsSuperadmin,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	// Reload with relations
	user, _ = s.repo.GetUserByID(ctx, user.ID)
	return ToUserDetailResponse(user), nil
}

func (s *superadminService) UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*UserDetailResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	user.Email = req.Email
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.IsSuperadmin = req.IsSuperadmin

	// Update password if provided
	if req.Password != "" {
		// Validate password strength
		if err := helper.ValidateStrongPassword(req.Password); err != nil {
			return nil, err
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashedPassword)
	}

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	// Reload with relations
	user, _ = s.repo.GetUserByID(ctx, user.ID)
	return ToUserDetailResponse(user), nil
}

func (s *superadminService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	return s.repo.DeleteUser(ctx, id)
}

// Company management
func (s *superadminService) ListCompanies(ctx context.Context, req *ListCompaniesRequest) (*ListCompaniesResponse, error) {
	companies, total, err := s.repo.ListAllCompanies(ctx, req)
	if err != nil {
		return nil, err
	}

	data := make([]CompanySummaryResponse, 0, len(companies))
	for _, c := range companies {
		data = append(data, ToCompanySummaryResponse(c))
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &ListCompaniesResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *superadminService) GetCompany(ctx context.Context, id uuid.UUID) (*CompanyDetailResponse, error) {
	company, err := s.repo.GetCompanyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if company == nil {
		return nil, errors.New("company not found")
	}

	// Get users associated with this company
	users, err := s.repo.GetUsersByCompanyID(ctx, id)
	if err != nil {
		return nil, err
	}

	return ToCompanyDetailResponse(company, users), nil
}

func (s *superadminService) CreateCompany(ctx context.Context, req *CreateCompanyRequest) (*CompanyDetailResponse, error) {
	company := &model.Company{
		Name:    req.Name,
		PICName: req.PICName,
		Address: req.Address,
		Email:   req.Email,
		Logo:    req.Logo,
	}

	if err := s.repo.CreateCompany(ctx, company); err != nil {
		return nil, err
	}

	// Seed default roles for the new company (Admin, Management)
	if err := roleFeature.SeedRolesForCompany(company.ID); err != nil {
		return nil, errors.New("failed to seed roles for company")
	}

	// If owner_email is provided, assign user as Admin
	if req.OwnerEmail != "" {
		// Find user by email
		var ownerUser model.User
		db := config.GetDBConnection()
		if err := db.Where("email = ?", req.OwnerEmail).First(&ownerUser).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// User doesn't exist, skip assignment
				// Superadmin can assign later via AssignUserToCompany
			} else {
				return nil, errors.New("failed to find owner user")
			}
		} else {
			// User exists, get global Admin role and assign (roles are now global)
			var adminRole model.Role
			if err := db.Where("company_id IS NULL AND LOWER(name) = ?", "admin").First(&adminRole).Error; err != nil {
				return nil, errors.New("failed to find Admin role")
			}

			// Check if user_company entry already exists
			var existingUserCompany model.UserCompany
			if err := db.Where("user_id = ? AND company_id = ?", ownerUser.ID, company.ID).First(&existingUserCompany).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// Create user_company entry
					userCompany := &model.UserCompany{
						UserID:    ownerUser.ID,
						CompanyID: company.ID,
						RoleID:    adminRole.ID,
						IsDefault: true,
					}
					if err := db.Create(userCompany).Error; err != nil {
						return nil, errors.New("failed to assign owner to company")
					}
				} else {
					return nil, errors.New("failed to check user company assignment")
				}
			} else {
				// Update existing entry
				existingUserCompany.RoleID = adminRole.ID
				existingUserCompany.IsDefault = true
				if err := db.Save(&existingUserCompany).Error; err != nil {
					return nil, errors.New("failed to update owner assignment")
				}
			}
		}
	}

	// Get users associated with this company
	users, err := s.repo.GetUsersByCompanyID(ctx, company.ID)
	if err != nil {
		return nil, err
	}

	return ToCompanyDetailResponse(company, users), nil
}

func (s *superadminService) UpdateCompany(ctx context.Context, id uuid.UUID, req *UpdateCompanyRequest) (*CompanyDetailResponse, error) {
	company, err := s.repo.GetCompanyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if company == nil {
		return nil, errors.New("company not found")
	}

	company.Name = req.Name
	company.PICName = req.PICName
	company.Address = req.Address
	company.Email = req.Email
	company.Logo = req.Logo

	if err := s.repo.UpdateCompany(ctx, company); err != nil {
		return nil, err
	}

	// Get users associated with this company
	users, err := s.repo.GetUsersByCompanyID(ctx, id)
	if err != nil {
		return nil, err
	}

	return ToCompanyDetailResponse(company, users), nil
}

func (s *superadminService) DeleteCompany(ctx context.Context, id uuid.UUID) error {
	company, err := s.repo.GetCompanyByID(ctx, id)
	if err != nil {
		return err
	}
	if company == nil {
		return errors.New("company not found")
	}

	return s.repo.DeleteCompany(ctx, id)
}

// User-Company assignment
func (s *superadminService) AssignUserToCompany(ctx context.Context, req *AssignUserRequest) error {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	companyID, err := uuid.Parse(req.CompanyID)
	if err != nil {
		return errors.New("invalid company ID")
	}

	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		return errors.New("invalid role ID")
	}

	userCompany := &model.UserCompany{
		UserID:    userID,
		CompanyID: companyID,
		RoleID:    roleID,
		IsDefault: req.IsDefault,
	}

	return s.repo.AssignUserToCompany(ctx, userCompany)
}

func (s *superadminService) RemoveUserFromCompany(ctx context.Context, userID, companyID uuid.UUID) error {
	return s.repo.RemoveUserFromCompany(ctx, userID, companyID)
}

func (s *superadminService) GetUserCompanies(ctx context.Context, userID uuid.UUID) (*UserCompaniesResponse, error) {
	userCompanies, err := s.repo.GetUserCompanies(ctx, userID)
	if err != nil {
		return nil, err
	}

	companies := make([]UserCompanyAssignment, 0, len(userCompanies))
	for _, uc := range userCompanies {
		assignment := UserCompanyAssignment{
			CompanyID: uc.CompanyID,
			RoleID:    uc.RoleID,
			IsDefault: uc.IsDefault,
		}
		if uc.Company != nil {
			assignment.CompanyName = uc.Company.Name
		}
		if uc.Role != nil {
			assignment.RoleName = uc.Role.Name
		}
		companies = append(companies, assignment)
	}

	return &UserCompaniesResponse{
		UserID:    userID,
		Companies: companies,
	}, nil
}

func (s *superadminService) GetDashboard(ctx context.Context, req *DashboardRequest) (*DashboardResponse, error) {
	data, err := s.repo.GetDashboard(ctx, req)
	if err != nil {
		return nil, err
	}

	// Convert repository data to response
	dailyTxns := make([]DailyTransactionByCompany, 0, len(data.DailyTransactions))
	for _, dt := range data.DailyTransactions {
		dailyTxns = append(dailyTxns, DailyTransactionByCompany{
			CompanyID:   dt.CompanyID,
			CompanyName: dt.CompanyName,
			Date:        dt.Date,
			Count:       dt.Count,
		})
	}

	companyTxns := make([]CompanyTransactionSummary, 0, len(data.CompanyTransactions))
	for _, ct := range data.CompanyTransactions {
		companyTxns = append(companyTxns, CompanyTransactionSummary{
			CompanyID:   ct.CompanyID,
			CompanyName: ct.CompanyName,
			TotalIn:     ct.TotalIn,
			TotalOut:    ct.TotalOut,
			TotalAdjust: ct.TotalAdjust,
			TotalInQty:  ct.TotalInQty,
			TotalOutQty: ct.TotalOutQty,
		})
	}

	return &DashboardResponse{
		TotalCompanies:     data.TotalCompanies,
		TotalUsers:         data.TotalUsers,
		DailyTransactions: dailyTxns,
		CompanyTransactions: companyTxns,
	}, nil
}

