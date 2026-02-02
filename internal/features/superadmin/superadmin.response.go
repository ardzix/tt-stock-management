package superadmin

import (
	"StockManagementServer/internal/model"
	"time"

	"github.com/google/uuid"
)

// User responses
type UserSummaryResponse struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	IsSuperadmin bool       `json:"is_superadmin"`
	Companies    []SimpleRef `json:"companies,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type UserDetailResponse struct {
	ID           uuid.UUID                 `json:"id"`
	Email        string                    `json:"email"`
	FirstName    string                    `json:"first_name"`
	LastName     string                    `json:"last_name"`
	IsSuperadmin bool                      `json:"is_superadmin"`
	Companies    []UserCompanyAssignment   `json:"companies,omitempty"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
}

type UserCompanyAssignment struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
	RoleID      uuid.UUID `json:"role_id"`
	RoleName    string    `json:"role_name"`
	IsDefault   bool      `json:"is_default"`
}

type ListUsersResponse struct {
	Data       []UserSummaryResponse `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
}

// Company responses
type CompanySummaryResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	PICName   string    `json:"pic_name"`
	Address   string    `json:"address"`
	Email     string    `json:"email"`
	Logo      string    `json:"logo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CompanyDetailResponse struct {
	ID        uuid.UUID              `json:"id"`
	Name      string                 `json:"name"`
	PICName   string                 `json:"pic_name"`
	Address   string                 `json:"address"`
	Email     string                 `json:"email"`
	Logo      string                 `json:"logo"`
	Users     []CompanyUserResponse  `json:"users,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type CompanyUserResponse struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	IsSuperadmin bool      `json:"is_superadmin"`
	RoleID       uuid.UUID `json:"role_id"`
	RoleName     string    `json:"role_name"`
	IsDefault    bool      `json:"is_default"`
}

type ListCompaniesResponse struct {
	Data       []CompanySummaryResponse `json:"data"`
	Total      int64                    `json:"total"`
	Page       int                      `json:"page"`
	Limit      int                      `json:"limit"`
	TotalPages int                      `json:"total_pages"`
}

// User-Company assignment responses
type UserCompaniesResponse struct {
	UserID    uuid.UUID               `json:"user_id"`
	Companies []UserCompanyAssignment `json:"companies"`
}

// Dashboard responses
type DashboardResponse struct {
	TotalCompanies    int64                    `json:"total_companies"`
	TotalUsers        int64                    `json:"total_users"`
	DailyTransactions []DailyTransactionByCompany `json:"daily_transactions"`
	CompanyTransactions []CompanyTransactionSummary `json:"company_transactions"`
}

// Data overview responses
type FacilityListItem struct {
	ID        uuid.UUID `json:"id"`
	Company   SimpleRef `json:"company"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	City      string    `json:"city"`
	Capacity  float64   `json:"capacity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type FacilityDetailResponse struct {
	ID        uuid.UUID  `json:"id"`
	Company   SimpleRef  `json:"company"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	City      string     `json:"city"`
	Capacity  float64    `json:"capacity"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type FacilitySKUListItem struct {
	ID                 uuid.UUID        `json:"id"`
	Company            SimpleRef        `json:"company"`
	Facility           SimpleRef        `json:"facility"`
	SKU                FacilitySKUSKU   `json:"sku"`
	Description        string           `json:"description"`
	LowStockThreshold  float64          `json:"low_stock_threshold"`
	HighStockThreshold float64          `json:"high_stock_threshold"`
	Status             string           `json:"status"`
	CreatedAt          time.Time        `json:"created_at"`
}

type FacilitySKUSKU struct {
	SKUID        uuid.UUID `json:"sku_id"`
	FacilitySKUID uuid.UUID `json:"facility_sku_id"`
	SKUName      string    `json:"sku_name"`
	SKUCode      string    `json:"sku_code"`
	Category     string    `json:"category"`
	Unit         string    `json:"unit"`
}

type CreatedByInfo struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Name      string    `json:"name"` // Full name (first_name + last_name)
}

type TransactionListItem struct {
	ID            uuid.UUID              `json:"id"`
	Company       SimpleRef               `json:"company"`
	TrxNo         string                  `json:"trx_no"`
	TrxType       string                  `json:"trx_type"`
	TrxDate       time.Time               `json:"trx_date"`
	Purpose       string                  `json:"purpose"`
	Endpoint      string                  `json:"endpoint"`
	CreatedBy     uuid.UUID               `json:"created_by"` // Deprecated: use CreatedByInfo instead
	CreatedByInfo *CreatedByInfo          `json:"created_by_info,omitempty"` // User info who created the transaction
	CreatedAt     time.Time               `json:"created_at"`
	Lines         []TransactionLineItem   `json:"lines"`
}

type TransactionLineItem struct {
	SKU      TransactionLineSKU `json:"sku"`
	Quantity float64            `json:"quantity"`
	Warehouse SimpleRef          `json:"warehouse"`
}

type TransactionLineSKU struct {
	SKUID        uuid.UUID `json:"sku_id"`
	FacilitySKUID uuid.UUID `json:"facility_sku_id"`
	SKUCode      string    `json:"sku_code"`
	SKUName      string    `json:"sku_name"`
	Unit         string    `json:"unit"`
}

type StockOnHandItem struct {
	ID           uuid.UUID        `json:"id"`
	Company      SimpleRef        `json:"company"`
	Facility     SimpleRef        `json:"facility"`
	SKU          StockOnHandSKU   `json:"sku"`
	OnHandQty    float64          `json:"on_hand_qty"`
	MinStock     float64          `json:"min_stock"`
	MaxStock     float64          `json:"max_stock"`
	Status       string           `json:"status"`
	LastMovement *time.Time       `json:"last_movement,omitempty"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

type StockOnHandSKU struct {
	SKUID         uuid.UUID `json:"sku_id"`
	FacilitySKUID  uuid.UUID `json:"facility_sku_id"`
	SKUName        string    `json:"sku_name"`
	SKUCode        string    `json:"sku_code"`
	Category       string    `json:"category"`
	Unit           string    `json:"unit"`
}

type ListFacilitiesResponse struct {
	Data       []FacilityListItem `json:"data"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	TotalPages int                `json:"total_pages"`
}

type ListFacilitySKUResponse struct {
	Data       []FacilitySKUListItem `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
}

type ListTransactionsResponse struct {
	Data             []TransactionListItem `json:"data"`
	Total            int64                 `json:"total"`
	Page             int                   `json:"page"`
	Limit            int                   `json:"limit"`
	TotalPages       int                   `json:"total_pages"`
	TotalIn          float64              `json:"total_in"`
	TotalOut         float64              `json:"total_out"`
	TotalInHandStock float64              `json:"total_in_hand_stock"`
}

type ListStockOnHandResponse struct {
	Data       []StockOnHandItem `json:"data"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
	TotalPages int               `json:"total_pages"`
}

// SimpleRef is a lightweight reference object (id + name)
type SimpleRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type DailyTransactionByCompany struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
	Date        string    `json:"date"` // YYYY-MM-DD
	Count       int64     `json:"count"`
}

type CompanyTransactionSummary struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
	TotalIn     int64     `json:"total_in"`      // Count of IN transactions
	TotalOut    int64     `json:"total_out"`     // Count of OUT transactions
	TotalAdjust int64     `json:"total_adjust"`  // Count of ADJUST_IN + ADJUST_OUT transactions
	TotalInQty  float64   `json:"total_in_qty"`  // Sum of quantities for IN + ADJUST_IN
	TotalOutQty float64   `json:"total_out_qty"` // Sum of quantities for OUT + ADJUST_OUT
}

// Helper functions
func ToUserSummaryResponse(u *model.User) UserSummaryResponse {
	resp := UserSummaryResponse{
		ID:           u.ID,
		Email:        u.Email,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		IsSuperadmin: u.IsSuperadmin,
		CreatedAt:    u.CreatedAt,
	}

	// Populate companies list
	if len(u.UserCompanies) > 0 {
		resp.Companies = make([]SimpleRef, 0, len(u.UserCompanies))
		for _, uc := range u.UserCompanies {
			if uc.Company != nil {
				resp.Companies = append(resp.Companies, SimpleRef{
					ID:   uc.Company.ID,
					Name: uc.Company.Name,
				})
			}
		}
	}

	return resp
}

func ToUserDetailResponse(u *model.User) *UserDetailResponse {
	resp := &UserDetailResponse{
		ID:           u.ID,
		Email:        u.Email,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		IsSuperadmin: u.IsSuperadmin,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}

	if len(u.UserCompanies) > 0 {
		resp.Companies = make([]UserCompanyAssignment, 0, len(u.UserCompanies))
		for _, uc := range u.UserCompanies {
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
			resp.Companies = append(resp.Companies, assignment)
		}
	}

	return resp
}

func ToCompanySummaryResponse(c *model.Company) CompanySummaryResponse {
	return CompanySummaryResponse{
		ID:        c.ID,
		Name:      c.Name,
		PICName:   c.PICName,
		Address:   c.Address,
		Email:     c.Email,
		Logo:      c.Logo,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func ToCompanyDetailResponse(c *model.Company, users []*model.User) *CompanyDetailResponse {
	resp := &CompanyDetailResponse{
		ID:        c.ID,
		Name:      c.Name,
		PICName:   c.PICName,
		Address:   c.Address,
		Email:     c.Email,
		Logo:      c.Logo,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}

	if len(users) > 0 {
		resp.Users = make([]CompanyUserResponse, 0, len(users))
		for _, u := range users {
			userResp := CompanyUserResponse{
				ID:           u.ID,
				Email:        u.Email,
				FirstName:    u.FirstName,
				LastName:     u.LastName,
				IsSuperadmin: u.IsSuperadmin,
			}

			// Get role info from UserCompanies for this company
			for _, uc := range u.UserCompanies {
				if uc.CompanyID == c.ID {
					userResp.RoleID = uc.RoleID
					userResp.IsDefault = uc.IsDefault
					if uc.Role != nil {
						userResp.RoleName = uc.Role.Name
					}
					break
				}
			}

			resp.Users = append(resp.Users, userResp)
		}
	}

	return resp
}

