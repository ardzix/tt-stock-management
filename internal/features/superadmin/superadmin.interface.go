package superadmin

import (
	"StockManagementServer/internal/model"
	"context"

	"github.com/google/uuid"
)

type SuperadminRepository interface {
	// User management
	ListAllUsers(ctx context.Context, req *ListUsersRequest) ([]*model.User, int64, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	CreateUser(ctx context.Context, user *model.User) error
	UpdateUser(ctx context.Context, user *model.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error

	// Company management
	ListAllCompanies(ctx context.Context, req *ListCompaniesRequest) ([]*model.Company, int64, error)
	GetCompanyByID(ctx context.Context, id uuid.UUID) (*model.Company, error)
	GetUsersByCompanyID(ctx context.Context, companyID uuid.UUID) ([]*model.User, error)
	CreateCompany(ctx context.Context, company *model.Company) error
	UpdateCompany(ctx context.Context, company *model.Company) error
	DeleteCompany(ctx context.Context, id uuid.UUID) error

	// User-Company assignment
	AssignUserToCompany(ctx context.Context, userCompany *model.UserCompany) error
	GetUserCompanies(ctx context.Context, userID uuid.UUID) ([]*model.UserCompany, error)
	RemoveUserFromCompany(ctx context.Context, userID, companyID uuid.UUID) error

	// Dashboard
	GetDashboard(ctx context.Context, req *DashboardRequest) (*DashboardData, error)
}

type DashboardData struct {
	TotalCompanies      int64
	TotalUsers          int64
	DailyTransactions   []DailyTransactionRow
	CompanyTransactions []CompanyTransactionRow
}

type DailyTransactionRow struct {
	CompanyID   uuid.UUID
	CompanyName string
	Date        string
	Count       int64
}

type CompanyTransactionRow struct {
	CompanyID   uuid.UUID
	CompanyName string
	TotalIn     int64
	TotalOut    int64
	TotalAdjust int64
	TotalInQty  float64
	TotalOutQty float64
}

type SuperadminService interface {
	// User management
	ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error)
	GetUser(ctx context.Context, id uuid.UUID) (*UserDetailResponse, error)
	CreateUser(ctx context.Context, req *CreateUserRequest) (*UserDetailResponse, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*UserDetailResponse, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error

	// Company management
	ListCompanies(ctx context.Context, req *ListCompaniesRequest) (*ListCompaniesResponse, error)
	GetCompany(ctx context.Context, id uuid.UUID) (*CompanyDetailResponse, error)
	CreateCompany(ctx context.Context, req *CreateCompanyRequest) (*CompanyDetailResponse, error)
	UpdateCompany(ctx context.Context, id uuid.UUID, req *UpdateCompanyRequest) (*CompanyDetailResponse, error)
	DeleteCompany(ctx context.Context, id uuid.UUID) error

	// User-Company assignment
	AssignUserToCompany(ctx context.Context, req *AssignUserRequest) error
	RemoveUserFromCompany(ctx context.Context, userID, companyID uuid.UUID) error
	GetUserCompanies(ctx context.Context, userID uuid.UUID) (*UserCompaniesResponse, error)

	// Dashboard
	GetDashboard(ctx context.Context, req *DashboardRequest) (*DashboardResponse, error)
}

