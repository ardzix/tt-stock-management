package user

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"context"
	"errors"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() IRepository {
	return &UserRepository{
		db: config.GetDBConnection(),
	}
}

func (r *UserRepository) GetPaginated(request *dt.Request, companyID uuid.UUID) (dt.PaginatedResponse[model.User], error) {
	var users []model.User
	var total int64
	
	// Build subquery to get distinct user IDs that belong to the company
	subQuery := r.db.
		Table("user_companies").
		Select("user_id").
		Where("company_id = ? AND deleted_at IS NULL", companyID).
		Group("user_id")
	
	// Count total - use subquery to get distinct user count
	countQuery := r.db.
		Model(&model.User{}).
		Where("id IN (?)", subQuery)
	
	// Apply search filter to count query if provided
	if request.SearchValue != "" && request.SearchColumns != "" {
		countQuery = countQuery.Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
			"%"+request.SearchValue+"%", "%"+request.SearchValue+"%", "%"+request.SearchValue+"%")
	}
	
	if err := countQuery.Count(&total).Error; err != nil {
		return dt.PaginatedResponse[model.User]{}, err
	}
	
	// Apply pagination
	page := request.Page
	if page < 1 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	
	// Build main query
	baseQuery := r.db.
		Where("id IN (?)", subQuery).
		Preload("UserCompanies", "company_id = ?", companyID).
		Preload("UserCompanies.Role")
	
	// Apply search if provided
	if request.SearchValue != "" && request.SearchColumns != "" {
		baseQuery = baseQuery.Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
			"%"+request.SearchValue+"%", "%"+request.SearchValue+"%", "%"+request.SearchValue+"%")
	}
	
	// Apply sorting
	if request.Sort != "" {
		order := "ASC"
		if request.Order == "desc" {
			order = "DESC"
		}
		baseQuery = baseQuery.Order(request.Sort + " " + order)
	} else {
		baseQuery = baseQuery.Order("created_at DESC")
	}
	
	// Execute query with pagination
	if err := baseQuery.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return dt.PaginatedResponse[model.User]{}, err
	}
	
	// Calculate total pages
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	
	return dt.PaginatedResponse[model.User]{
		Records:    users,
		TotalCount: int(total),
		TotalPages: totalPages,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (repo *UserRepository) FindByEmail(email string, user *model.User) error {
	result := repo.db.Where("email = ?", email).First(user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// User not found is not an error in this context
			return nil
		}
		return result.Error
	}
	return nil
}

func (repo *UserRepository) FindById(userID uuid.UUID, user *model.User) error {
	err := repo.db.Where("id = ?", userID).First(user).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *UserRepository) Create(tx interface{}, user *model.User) error {
	db := tx.(*gorm.DB)
	return db.Create(user).Error
}

func (repo *UserRepository) Update(userID uuid.UUID, user *model.User) error {
	err := repo.db.Where("id = ?", userID).Clauses(clause.Returning{}).Updates(user).Error
	if err != nil {
		helper.Exception(err)
		return err
	}

	return nil
}

func (repo *UserRepository) Delete(userID uuid.UUID) error {
	result := repo.db.Where("id = ?", userID).Delete(&model.User{})
	if result.RowsAffected == 0 {
		return result.Error
	}

	return nil
}

// UpdateUserCompanyRole updates the role for a user in a specific company
func (repo *UserRepository) UpdateUserCompanyRole(ctx context.Context, userID, companyID, roleID uuid.UUID) error {
	return repo.db.WithContext(ctx).
		Model(&model.UserCompany{}).
		Where("user_id = ? AND company_id = ?", userID, companyID).
		Update("role_id", roleID).Error
}

// HasAccessToCompany checks if user has access to a company
func (repo *UserRepository) HasAccessToCompany(ctx context.Context, userID, companyID uuid.UUID) (bool, error) {
	var count int64
	err := repo.db.WithContext(ctx).
		Model(&model.UserCompany{}).
		Where("user_id = ? AND company_id = ? AND deleted_at IS NULL", userID, companyID).
		Count(&count).Error
	return count > 0, err
}
