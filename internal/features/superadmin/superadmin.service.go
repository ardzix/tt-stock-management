package superadmin

import (
	"StockManagementServer/internal/config"
	roleFeature "StockManagementServer/internal/features/role"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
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

	// If not superadmin, assign user to company with Admin role
	if !req.IsSuperadmin && req.CompanyID != "" {
		companyID, err := uuid.Parse(req.CompanyID)
		if err != nil {
			return nil, errors.New("invalid company_id format")
		}

		// Verify company exists
		company, err := s.repo.GetCompanyByID(ctx, companyID)
		if err != nil || company == nil {
			return nil, errors.New("company not found")
		}

		// Get global Admin role
		db := config.GetDBConnection()
		var adminRole model.Role
		if err := db.Where("company_id IS NULL AND LOWER(name) = ?", "admin").First(&adminRole).Error; err != nil {
			// If Admin role doesn't exist, seed global roles first
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := roleFeature.SeedGlobalRoles(); err != nil {
					return nil, errors.New("failed to seed global roles")
				}
				// Try again after seeding
				if err := db.Where("company_id IS NULL AND LOWER(name) = ?", "admin").First(&adminRole).Error; err != nil {
					return nil, errors.New("failed to find Admin role")
				}
			} else {
				return nil, errors.New("failed to find Admin role")
			}
		}

		// Check if user_company entry already exists
		var existingUserCompany model.UserCompany
		if err := db.Where("user_id = ? AND company_id = ?", user.ID, companyID).First(&existingUserCompany).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Create user_company entry
				userCompany := &model.UserCompany{
					UserID:    user.ID,
					CompanyID: companyID,
					RoleID:    adminRole.ID,
					IsDefault: true,
				}
				if err := s.repo.AssignUserToCompany(ctx, userCompany); err != nil {
					return nil, errors.New("failed to assign user to company")
				}
			} else {
				return nil, errors.New("failed to check user company assignment")
			}
		} else {
			// Update existing entry
			existingUserCompany.RoleID = adminRole.ID
			existingUserCompany.IsDefault = true
			db := config.GetDBConnection()
			if err := db.Save(&existingUserCompany).Error; err != nil {
				return nil, errors.New("failed to update user company assignment")
			}
		}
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
	// Note: We set password to empty string if not provided, so repository knows not to update it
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
	} else {
		// Keep existing password - set to empty so repository knows not to update
		user.Password = ""
	}

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	// Handle company assignment based on IsSuperadmin flag
	db := config.GetDBConnection()
	
	if req.IsSuperadmin {
		// If user is now superadmin, remove all company associations
		if err := db.Where("user_id = ?", user.ID).Delete(&model.UserCompany{}).Error; err != nil {
			return nil, errors.New("failed to remove user from companies")
		}
	} else if req.CompanyID != "" {
		// If not superadmin, assign/update company association
		companyID, err := uuid.Parse(req.CompanyID)
		if err != nil {
			return nil, errors.New("invalid company_id format")
		}

		// Verify company exists
		company, err := s.repo.GetCompanyByID(ctx, companyID)
		if err != nil || company == nil {
			return nil, errors.New("company not found")
		}

		// Get global Admin role
		var adminRole model.Role
		if err := db.Where("company_id IS NULL AND LOWER(name) = ?", "admin").First(&adminRole).Error; err != nil {
			// If Admin role doesn't exist, seed global roles first
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := roleFeature.SeedGlobalRoles(); err != nil {
					return nil, errors.New("failed to seed global roles")
				}
				// Try again after seeding
				if err := db.Where("company_id IS NULL AND LOWER(name) = ?", "admin").First(&adminRole).Error; err != nil {
					return nil, errors.New("failed to find Admin role")
				}
			} else {
				return nil, errors.New("failed to find Admin role")
			}
		}

		// Check if user_company entry already exists
		var existingUserCompany model.UserCompany
		if err := db.Where("user_id = ? AND company_id = ?", user.ID, companyID).First(&existingUserCompany).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Create user_company entry
				userCompany := &model.UserCompany{
					UserID:    user.ID,
					CompanyID: companyID,
					RoleID:    adminRole.ID,
					IsDefault: true,
				}
				if err := s.repo.AssignUserToCompany(ctx, userCompany); err != nil {
					return nil, errors.New("failed to assign user to company")
				}
			} else {
				return nil, errors.New("failed to check user company assignment")
			}
		} else {
			// Update existing entry
			existingUserCompany.RoleID = adminRole.ID
			existingUserCompany.IsDefault = true
			if err := db.Save(&existingUserCompany).Error; err != nil {
				return nil, errors.New("failed to update user company assignment")
			}
		}

		// Remove user from other companies (keep only the specified company)
		if err := db.Where("user_id = ? AND company_id != ?", user.ID, companyID).Delete(&model.UserCompany{}).Error; err != nil {
			return nil, errors.New("failed to remove user from other companies")
		}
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

// Data overview (superadmin read-only)
func (s *superadminService) ListFacilities(ctx context.Context, req *ListFacilitiesRequest) (*ListFacilitiesResponse, error) {
	page, limit := normalizePagination(req.Page, req.Limit)
	filter := &ListFacilitiesFilter{
		Page:   page,
		Limit:  limit,
		Search: req.Search,
		Status: req.Status,
	}
	if req.CompanyID != "" {
		if id, err := uuid.Parse(req.CompanyID); err == nil {
			filter.CompanyID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid company_id")
		}
	}

	items, total, err := s.repo.ListFacilities(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	respData := make([]FacilityListItem, 0, len(items))
	companyMap, _ := s.loadCompanyNames(ctx, itemsCompanyIDsFromFacilities(items))
	for _, f := range items {
		company := companyMap[f.CompanyID]
		respData = append(respData, FacilityListItem{
			ID:        f.ID,
			Company:   company,
			Code:      f.Code,
			Name:      f.Name,
			Address:   f.Address,
			City:      f.City,
			Capacity:  f.Capacity,
			Status:    f.Status,
			CreatedAt: f.CreatedAt,
		})
	}

	return &ListFacilitiesResponse{
		Data:       respData,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *superadminService) GetFacility(ctx context.Context, id uuid.UUID) (*FacilityDetailResponse, error) {
	facility, err := s.repo.GetFacilityByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if facility == nil {
		return nil, errors.New("facility not found")
	}

	// Load company name
	companyMap, _ := s.loadCompanyNames(ctx, []uuid.UUID{facility.CompanyID})
	company := companyMap[facility.CompanyID]

	resp := &FacilityDetailResponse{
		ID:        facility.ID,
		Company:   company,
		Code:      facility.Code,
		Name:      facility.Name,
		Address:   facility.Address,
		City:      facility.City,
		Capacity:  facility.Capacity,
		Status:    facility.Status,
		CreatedAt: facility.CreatedAt,
		UpdatedAt: facility.UpdatedAt,
	}

	if facility.DeletedAt.Valid {
		deletedAt := facility.DeletedAt.Time
		resp.DeletedAt = &deletedAt
	}

	return resp, nil
}

func (s *superadminService) ListFacilitySKUs(ctx context.Context, req *ListFacilitySKURequest) (*ListFacilitySKUResponse, error) {
	page, limit := normalizePagination(req.Page, req.Limit)
	filter := &ListFacilitySKUFilter{
		Page:   page,
		Limit:  limit,
		Search: req.Search,
	}
	if req.CompanyID != "" {
		if id, err := uuid.Parse(req.CompanyID); err == nil {
			filter.CompanyID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid company_id")
		}
	}
	if req.FacilityID != "" {
		if id, err := uuid.Parse(req.FacilityID); err == nil {
			filter.FacilityID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid facility_id")
		}
	}
	if req.SkuID != "" {
		if id, err := uuid.Parse(req.SkuID); err == nil {
			filter.SkuID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid sku_id")
		}
	}

	items, total, err := s.repo.ListFacilitySKUs(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	companyMap, _ := s.loadCompanyNames(ctx, itemsCompanyIDsFromFacilitySKUs(items))
	facilityMap, _ := s.loadFacilityNames(ctx, itemsFacilityIDsFromFacilitySKUs(items))
	skuMap, _ := s.loadSKUDetails(ctx, itemsSKUIDsFromFacilitySKUs(items))

	respData := make([]FacilitySKUListItem, 0, len(items))
	for _, it := range items {
		skuDetail := skuMap[it.SkuId]
		respData = append(respData, FacilitySKUListItem{
			ID:                 it.ID,
			Company:            companyMap[it.CompanyID],
			Facility:           facilityMap[it.FacilityID],
			SKU: FacilitySKUSKU{
				SKUID:        skuDetail.SKUID,
				FacilitySKUID: it.ID, // facility_sku_id is the FacilitySKU.ID
				SKUName:      skuDetail.SKUName,
				SKUCode:      skuDetail.SKUCode,
				Category:     skuDetail.Category,
				Unit:         skuDetail.Unit,
			},
			Description:        it.Description,
			LowStockThreshold:  it.LowStockThreshold,
			HighStockThreshold: it.HighStockThreshold,
			Status:             it.Status,
			CreatedAt:          it.CreatedAt,
		})
	}

	return &ListFacilitySKUResponse{
		Data:       respData,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *superadminService) ListTransactions(ctx context.Context, req *ListTransactionsRequest) (*ListTransactionsResponse, error) {
	page, limit := normalizePagination(req.Page, req.Limit)
	filter := &ListTransactionsFilter{
		Page:    page,
		Limit:   limit,
		TrxType: req.TrxType,
	}

	if req.CompanyID != "" {
		if id, err := uuid.Parse(req.CompanyID); err == nil {
			filter.CompanyID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid company_id")
		}
	}
	if req.FacilityID != "" {
		if id, err := uuid.Parse(req.FacilityID); err == nil {
			filter.FacilityID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid facility_id")
		}
	}
	if req.DateFrom != "" {
		if t, err := time.Parse("2006-01-02", req.DateFrom); err == nil {
			filter.DateFrom = &t
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid date_from format, use YYYY-MM-DD")
		}
	}
	if req.DateTo != "" {
		if t, err := time.Parse("2006-01-02", req.DateTo); err == nil {
			filter.DateTo = &t
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid date_to format, use YYYY-MM-DD")
		}
	}

	items, total, err := s.repo.ListTransactions(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	companyMap, _ := s.loadCompanyNames(ctx, itemsCompanyIDsFromTransactions(items))

	// Collect all SKU IDs and Facility IDs from transaction lines
	var skuIDs []uuid.UUID
	var facilityIDs []uuid.UUID
	for _, it := range items {
		for _, line := range it.Lines {
			skuIDs = append(skuIDs, line.SkuId)
			facilityIDs = append(facilityIDs, line.FacilityID)
		}
	}

	// Load SKU details and Facility names
	skuMap, _ := s.loadSKUDetails(ctx, dedupUUID(skuIDs))
	facilityMap, _ := s.loadFacilityNames(ctx, dedupUUID(facilityIDs))

	// Load FacilitySKU IDs for facility_sku_id
	facilitySKUMap := make(map[string]uuid.UUID) // key: "facility_id:sku_id"
	if len(facilityIDs) > 0 && len(skuIDs) > 0 {
		var facilitySKUs []model.FacilitySKU
		config.GetDBConnection().WithContext(ctx).
			Select("id", "facility_id", "sku_id").
			Where("facility_id IN ? AND sku_id IN ? AND deleted_at IS NULL", dedupUUID(facilityIDs), dedupUUID(skuIDs)).
			Find(&facilitySKUs)
		for _, fs := range facilitySKUs {
			key := fmt.Sprintf("%s:%s", fs.FacilityID.String(), fs.SkuId.String())
			facilitySKUMap[key] = fs.ID
		}
	}

	// Calculate totals from transaction lines
	var totalIn float64
	var totalOut float64

	respData := make([]TransactionListItem, 0, len(items))
	for _, it := range items {
		// Build lines array
		lines := make([]TransactionLineItem, 0, len(it.Lines))
		for _, line := range it.Lines {
			// Accumulate totals based on transaction type and line quantities
			switch it.TrxType {
			case model.TrxTypeIn, model.TrxTypeAdjustIn:
				totalIn += line.Qty
			case model.TrxTypeOut, model.TrxTypeAdjustOut:
				totalOut += line.Qty
			}

			// Get SKU details
			skuDetail := skuMap[line.SkuId]
			
			// Get facility_sku_id
			key := fmt.Sprintf("%s:%s", line.FacilityID.String(), line.SkuId.String())
			facilitySKUID := facilitySKUMap[key]
			if facilitySKUID == uuid.Nil {
				facilitySKUID = uuid.Nil // Will be empty UUID if not found
			}

			// Get warehouse (facility)
			warehouse := facilityMap[line.FacilityID]
			if warehouse.ID == uuid.Nil {
				warehouse = SimpleRef{ID: line.FacilityID, Name: ""} // Fallback if not found
			}

			lines = append(lines, TransactionLineItem{
				SKU: TransactionLineSKU{
					SKUID:        line.SkuId,
					FacilitySKUID: facilitySKUID,
					SKUCode:      skuDetail.SKUCode,
					SKUName:      skuDetail.SKUName,
					Unit:         skuDetail.Unit,
				},
				Quantity: line.Qty,
				Warehouse: warehouse,
			})
		}

		item := TransactionListItem{
			ID:        it.ID,
			Company:   companyMap[it.CompanyID],
			TrxNo:     it.TrxNo,
			TrxType:   it.TrxType,
			TrxDate:   it.TrxDate,
			Purpose:   it.Purpose,
			Endpoint:  it.Endpoint,
			CreatedBy: it.CreatedBy,
			CreatedAt: it.CreatedAt,
			Lines:     lines,
		}

		// Include created by user info if user is loaded
		if it.CreatedByUser != nil {
			name := strings.TrimSpace(it.CreatedByUser.FirstName + " " + it.CreatedByUser.LastName)
			if name == "" {
				name = it.CreatedByUser.Email
			}
			item.CreatedByInfo = &CreatedByInfo{
				ID:        it.CreatedByUser.ID,
				Email:     it.CreatedByUser.Email,
				FirstName: it.CreatedByUser.FirstName,
				LastName:  it.CreatedByUser.LastName,
				Name:      name,
			}
		}

		respData = append(respData, item)
	}

	return &ListTransactionsResponse{
		Data:             respData,
		Total:            total,
		Page:             page,
		Limit:            limit,
		TotalPages:       totalPages,
		TotalIn:          totalIn,
		TotalOut:         totalOut,
		TotalInHandStock: totalIn - totalOut,
	}, nil
}

func (s *superadminService) ListStockOnHand(ctx context.Context, req *ListStockOnHandRequest) (*ListStockOnHandResponse, error) {
	page, limit := normalizePagination(req.Page, req.Limit)
	filter := &ListStockOnHandFilter{
		Page:  page,
		Limit: limit,
	}
	if req.CompanyID != "" {
		if id, err := uuid.Parse(req.CompanyID); err == nil {
			filter.CompanyID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid company_id")
		}
	}
	if req.FacilityID != "" {
		if id, err := uuid.Parse(req.FacilityID); err == nil {
			filter.FacilityID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid facility_id")
		}
	}
	if req.SkuID != "" {
		if id, err := uuid.Parse(req.SkuID); err == nil {
			filter.SkuID = &id
		} else {
			return nil, helper.NewCustomError(fiber.StatusBadRequest, "invalid sku_id")
		}
	}
	if req.Status != "" {
		filter.Status = req.Status
	}

	items, total, err := s.repo.ListStockOnHand(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	// Get company and facility names
	companyIDs := make([]uuid.UUID, 0, len(items))
	facilityIDs := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		companyIDs = append(companyIDs, it.CompanyID)
		facilityIDs = append(facilityIDs, it.FacilityID)
	}
	companyMap, _ := s.loadCompanyNames(ctx, companyIDs)
	facilityMap, _ := s.loadFacilityNames(ctx, facilityIDs)

	respData := make([]StockOnHandItem, 0, len(items))
	for _, it := range items {
		respData = append(respData, StockOnHandItem{
			ID:        it.BalanceID,
			Company:   companyMap[it.CompanyID],
			Facility:  facilityMap[it.FacilityID],
			SKU: StockOnHandSKU{
				SKUID:        it.SKUID,
				FacilitySKUID: it.FacilitySKUID,
				SKUName:      it.SKUName,
				SKUCode:      it.SKUCode,
				Category:     it.Category,
				Unit:         it.Unit,
			},
			OnHandQty:    it.OnHandQty,
			MinStock:     it.MinStock,
			MaxStock:     it.MaxStock,
			Status:       it.Status,
			LastMovement: it.LastMovement,
			UpdatedAt:    it.UpdatedAt,
		})
	}

	return &ListStockOnHandResponse{
		Data:       respData,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// normalizePagination ensures consistent pagination defaults for service layer
func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

// --- helpers to load reference names in batch ---

func (s *superadminService) loadCompanyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]SimpleRef, error) {
	res := make(map[uuid.UUID]SimpleRef)
	if len(ids) == 0 {
		return res, nil
	}
	unique := dedupUUID(ids)
	var companies []model.Company
	if err := config.GetDBConnection().WithContext(ctx).Select("id", "name").Where("id IN ?", unique).Find(&companies).Error; err != nil {
		return res, err
	}
	for _, c := range companies {
		res[c.ID] = SimpleRef{ID: c.ID, Name: c.Name}
	}
	return res, nil
}

func (s *superadminService) loadFacilityNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]SimpleRef, error) {
	res := make(map[uuid.UUID]SimpleRef)
	if len(ids) == 0 {
		return res, nil
	}
	unique := dedupUUID(ids)
	var facilities []model.Facility
	if err := config.GetDBConnection().WithContext(ctx).Select("id", "name").Where("id IN ?", unique).Find(&facilities).Error; err != nil {
		return res, err
	}
	for _, f := range facilities {
		res[f.ID] = SimpleRef{ID: f.ID, Name: f.Name}
	}
	return res, nil
}

func (s *superadminService) loadSKUNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]SimpleRef, error) {
	res := make(map[uuid.UUID]SimpleRef)
	if len(ids) == 0 {
		return res, nil
	}
	unique := dedupUUID(ids)
	var skus []model.SKU
	if err := config.GetDBConnection().WithContext(ctx).Select("id", "name").Where("id IN ? AND deleted_at IS NULL", unique).Find(&skus).Error; err != nil {
		return res, err
	}
	for _, ssku := range skus {
		res[ssku.ID] = SimpleRef{ID: ssku.ID, Name: ssku.Name}
	}
	return res, nil
}

// SKUDetail contains full SKU information
type SKUDetail struct {
	SKUID   uuid.UUID
	SKUName string
	SKUCode string
	Category string
	Unit    string
}

func (s *superadminService) loadSKUDetails(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]SKUDetail, error) {
	res := make(map[uuid.UUID]SKUDetail)
	if len(ids) == 0 {
		return res, nil
	}
	unique := dedupUUID(ids)
	var skus []model.SKU
	if err := config.GetDBConnection().WithContext(ctx).Select("id", "sku_code", "name", "category", "unit").Where("id IN ? AND deleted_at IS NULL", unique).Find(&skus).Error; err != nil {
		return res, err
	}
	for _, ssku := range skus {
		res[ssku.ID] = SKUDetail{
			SKUID:    ssku.ID,
			SKUName:  ssku.Name,
			SKUCode:  ssku.SKUCode,
			Category: ssku.Category,
			Unit:     ssku.Unit,
		}
	}
	return res, nil
}

// gather ids helpers
func dedupUUID(ids []uuid.UUID) []uuid.UUID {
	m := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		m[id] = struct{}{}
	}
	out := make([]uuid.UUID, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	return out
}

func itemsCompanyIDsFromFacilities(items []*model.Facility) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.CompanyID)
	}
	return ids
}

func itemsCompanyIDsFromFacilitySKUs(items []*model.FacilitySKU) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.CompanyID)
	}
	return ids
}

func itemsFacilityIDsFromFacilitySKUs(items []*model.FacilitySKU) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.FacilityID)
	}
	return ids
}

func itemsSKUIDsFromFacilitySKUs(items []*model.FacilitySKU) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.SkuId)
	}
	return ids
}

func itemsCompanyIDsFromTransactions(items []*model.StockTransaction) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.CompanyID)
	}
	return ids
}

func itemsCompanyIDsFromStockBalances(items []*model.StockBalance) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.CompanyID)
	}
	return ids
}

func itemsFacilityIDsFromStockBalances(items []*model.StockBalance) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.FacilityID)
	}
	return ids
}

func itemsSKUIDsFromStockBalances(items []*model.StockBalance) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.SkuId)
	}
	return ids
}

