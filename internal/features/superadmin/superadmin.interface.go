package superadmin

import (
	"StockManagementServer/internal/model"
	"context"
	"time"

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

	// Data overview (superadmin read-only)
	ListFacilities(ctx context.Context, filter *ListFacilitiesFilter) ([]*model.Facility, int64, error)
	GetFacilityByID(ctx context.Context, id uuid.UUID) (*model.Facility, error)
	ListFacilitySKUs(ctx context.Context, filter *ListFacilitySKUFilter) ([]*model.FacilitySKU, int64, error)
	ListTransactions(ctx context.Context, filter *ListTransactionsFilter) ([]*model.StockTransaction, int64, error)
	ListStockOnHand(ctx context.Context, filter *ListStockOnHandFilter) ([]*StockOnHandData, int64, error)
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

	// Data overview (superadmin read-only)
	ListFacilities(ctx context.Context, req *ListFacilitiesRequest) (*ListFacilitiesResponse, error)
	GetFacility(ctx context.Context, id uuid.UUID) (*FacilityDetailResponse, error)
	ListFacilitySKUs(ctx context.Context, req *ListFacilitySKURequest) (*ListFacilitySKUResponse, error)
	ListTransactions(ctx context.Context, req *ListTransactionsRequest) (*ListTransactionsResponse, error)
	ListStockOnHand(ctx context.Context, req *ListStockOnHandRequest) (*ListStockOnHandResponse, error)
}

// Filters for repository (typed)
type ListFacilitiesFilter struct {
	CompanyID *uuid.UUID
	Search    string
	Status    string
	Page      int
	Limit     int
}

type ListFacilitySKUFilter struct {
	CompanyID  *uuid.UUID
	FacilityID *uuid.UUID
	SkuID      *uuid.UUID
	Search     string
	Page       int
	Limit      int
}

type ListTransactionsFilter struct {
	CompanyID  *uuid.UUID
	FacilityID *uuid.UUID
	TrxType    string
	DateFrom   *time.Time
	DateTo     *time.Time
	Page       int
	Limit      int
}

type ListStockOnHandFilter struct {
	CompanyID  *uuid.UUID
	FacilityID *uuid.UUID
	SkuID      *uuid.UUID
	Status     string // optional: optimal, low, out_of_stock, overstock (comma-separated for multiple)
	Page       int
	Limit      int
}

// StockOnHandData contains all data needed for stock on-hand response
type StockOnHandData struct {
	BalanceID     uuid.UUID
	CompanyID     uuid.UUID
	FacilityID    uuid.UUID
	SKUID         uuid.UUID
	OnHandQty     float64
	UpdatedAt     time.Time
	FacilitySKUID uuid.UUID
	SKUCode       string
	SKUName       string
	Category      string
	Unit          string
	MinStock      float64
	MaxStock      float64
	Status        string
	LastMovement  *time.Time
}

