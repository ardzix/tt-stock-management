package superadmin

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type superadminRepository struct {
	db *gorm.DB
}

func NewSuperadminRepository(db *gorm.DB) SuperadminRepository {
	return &superadminRepository{db: db}
}

// User management
func (r *superadminRepository) ListAllUsers(ctx context.Context, req *ListUsersRequest) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	query := r.db.WithContext(ctx).Model(&model.User{})

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?", searchPattern, searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	return users, total, err
}

func (r *superadminRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).
		Preload("UserCompanies.Company").
		Preload("UserCompanies.Role").
		Where("id = ?", id).
		First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *superadminRepository) CreateUser(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *superadminRepository) UpdateUser(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *superadminRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, "id = ?", id).Error
}

// Company management
func (r *superadminRepository) ListAllCompanies(ctx context.Context, req *ListCompaniesRequest) ([]*model.Company, int64, error) {
	var companies []*model.Company
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Company{})

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("name ILIKE ?", searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&companies).Error

	return companies, total, err
}

func (r *superadminRepository) GetCompanyByID(ctx context.Context, id uuid.UUID) (*model.Company, error) {
	var company model.Company
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&company).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &company, nil
}

func (r *superadminRepository) GetUsersByCompanyID(ctx context.Context, companyID uuid.UUID) ([]*model.User, error) {
	var users []*model.User
	err := r.db.WithContext(ctx).
		Joins("INNER JOIN user_companies ON user_companies.user_id = users.id").
		Where("user_companies.company_id = ? AND user_companies.deleted_at IS NULL", companyID).
		Preload("UserCompanies", "company_id = ?", companyID).
		Preload("UserCompanies.Role").
		Find(&users).Error
	return users, err
}

func (r *superadminRepository) CreateCompany(ctx context.Context, company *model.Company) error {
	return r.db.WithContext(ctx).Create(company).Error
}

func (r *superadminRepository) UpdateCompany(ctx context.Context, company *model.Company) error {
	return r.db.WithContext(ctx).Save(company).Error
}

func (r *superadminRepository) DeleteCompany(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.Company{}, "id = ?", id).Error
}

// User-Company assignment
func (r *superadminRepository) AssignUserToCompany(ctx context.Context, userCompany *model.UserCompany) error {
	return r.db.WithContext(ctx).Create(userCompany).Error
}

func (r *superadminRepository) GetUserCompanies(ctx context.Context, userID uuid.UUID) ([]*model.UserCompany, error) {
	var userCompanies []*model.UserCompany
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("Role").
		Where("user_id = ?", userID).
		Find(&userCompanies).Error
	return userCompanies, err
}

func (r *superadminRepository) RemoveUserFromCompany(ctx context.Context, userID, companyID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Delete(&model.UserCompany{}, "user_id = ? AND company_id = ?", userID, companyID).Error
}

