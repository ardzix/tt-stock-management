package superadmin

// User management requests
type ListUsersRequest struct {
	Search    string `query:"search"`     // Search by email, first name, or last name
	CompanyID string `query:"company_id"` // Filter by company ID (optional UUID)
	Page      int    `query:"page"`
	Limit     int    `query:"limit"`
}

type CreateUserRequest struct {
	Email        string `json:"email" validate:"required,email"`
	Password     string `json:"password" validate:"required,min=8"`
	FirstName    string `json:"first_name" validate:"required"`
	LastName     string `json:"last_name" validate:"required"`
	IsSuperadmin bool   `json:"is_superadmin"`
	CompanyID    string `json:"company_id"` // Required if IsSuperadmin=false, must be empty if IsSuperadmin=true
}

type UpdateUserRequest struct {
	Email        string `json:"email" validate:"required,email"`
	FirstName    string `json:"first_name" validate:"required"`
	LastName     string `json:"last_name" validate:"required"`
	IsSuperadmin bool   `json:"is_superadmin"`
	Password     string `json:"password"` // Optional: only update if provided
	CompanyID    string `json:"company_id"` // Required if IsSuperadmin=false, must be empty if IsSuperadmin=true
}

// Company management requests
type ListCompaniesRequest struct {
	Search string `query:"search"` // Search by company name
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
}

type CreateCompanyRequest struct {
	Name      string `json:"name" validate:"required"`
	PICName   string `json:"pic_name"`
	Address   string `json:"address"`
	Email     string `json:"email" validate:"omitempty,email"`
	Logo      string `json:"logo"`
	OwnerEmail string `json:"owner_email" validate:"omitempty,email"` // Optional: email of user to assign as Admin
}

type UpdateCompanyRequest struct {
	Name    string `json:"name" validate:"required"`
	PICName string `json:"pic_name"`
	Address string `json:"address"`
	Email   string `json:"email" validate:"omitempty,email"`
	Logo    string `json:"logo"`
}

// User-Company assignment requests
type AssignUserRequest struct {
	UserID    string `json:"user_id" validate:"required,uuid"`
	CompanyID string `json:"company_id" validate:"required,uuid"`
	RoleID    string `json:"role_id" validate:"required,uuid"`
	IsDefault bool   `json:"is_default"`
}

// Dashboard request
type DashboardRequest struct {
	DateFrom  string `query:"date_from"`  // Format: YYYY-MM-DD (optional)
	DateTo    string `query:"date_to"`    // Format: YYYY-MM-DD (optional)
	CompanyID string `query:"company_id"` // UUID (optional)
}

// Data overview requests (superadmin read-only)
type ListFacilitiesRequest struct {
	CompanyID string `query:"company_id"` // optional UUID
	Search    string `query:"search"`     // search by code/name
	Status    string `query:"status"`     // filter by status (active/inactive)
	Page      int    `query:"page"`
	Limit     int    `query:"limit"`
}

type ListFacilitySKURequest struct {
	CompanyID  string `query:"company_id"`  // optional UUID
	FacilityID string `query:"facility_id"` // optional UUID
	SkuID      string `query:"sku_id"`      // optional UUID
	Search     string `query:"search"`      // search by description
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

type ListTransactionsRequest struct {
	CompanyID  string `query:"company_id"`  // optional UUID
	FacilityID string `query:"facility_id"` // optional UUID
	TrxType    string `query:"trx_type"`    // optional: IN, OUT, ADJUST_IN, ADJUST_OUT
	DateFrom   string `query:"date_from"`   // YYYY-MM-DD
	DateTo     string `query:"date_to"`     // YYYY-MM-DD
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

type ListStockOnHandRequest struct {
	CompanyID  string `query:"company_id"`  // optional UUID
	FacilityID string `query:"facility_id"` // optional UUID
	SkuID      string `query:"sku_id"`      // optional UUID
	Status     string `query:"status"`      // optional: optimal, low, out_of_stock, overstock (comma-separated for multiple)
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

