package stock

import (
	"encoding/json"
	"time"
)

type StockLineRequest struct {
	FacilitySKUID string   `json:"facility_sku_id" validate:"required,uuid"`
	Qty           *float64 `json:"qty" validate:"required,gte=0"` // For IN/OUT: transaction qty (must be > 0). For ADJUST: physical stock count (can be 0)
	UOM           string   `json:"uom" validate:"omitempty,max=50"` // Optional: will use SKU.Unit if not provided
	Note          string   `json:"note"`
}

type CreateStockTransactionRequest struct {
	TrxType       string             `json:"trx_type" validate:"required,oneof=IN OUT ADJUST ADJUST_IN ADJUST_OUT"`
	TrxDate       JSONDate           `json:"trx_date" validate:"required"`
	ReferenceNo   string             `json:"reference_no"`
	ReferenceType string             `json:"reference_type"`
	Purpose       string             `json:"purpose" validate:"omitempty,oneof=Sparepart Transfer Consumption Other"`
	Endpoint      string             `json:"endpoint"`
	VehicleID     string             `json:"vehicle_id" validate:"omitempty,uuid"`     // Optional vehicle UUID (FK to vehicles table)
	VehicleText   string             `json:"vehicle_text" validate:"omitempty,max=255"` // Optional vehicle text (free text alternative)
	Note          string             `json:"note"`
	Lines         []StockLineRequest `json:"lines" validate:"required,min=1,dive"`
}

// JSONDate is a custom type to handle date parsing from JSON
type JSONDate time.Time

// UnmarshalJSON implements custom JSON unmarshaling for dates
func (j *JSONDate) UnmarshalJSON(b []byte) error {
	s := string(b)
	// Remove quotes
	s = s[1 : len(s)-1]

	// Try multiple date formats
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z07:00",
		time.RFC3339,
	}

	var t time.Time
	var err error
	for _, format := range formats {
		t, err = time.Parse(format, s)
		if err == nil {
			*j = JSONDate(t)
			return nil
		}
	}

	return err
}

// MarshalJSON implements custom JSON marshaling for dates
func (j JSONDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(j))
}

// Time returns the underlying time.Time value
func (j JSONDate) Time() time.Time {
	return time.Time(j)
}

type ListStockTransactionRequest struct {
	TrxType    string `query:"trx_type"`
	DateFrom   string `query:"date_from"`
	DateTo     string `query:"date_to"`
	FacilityID string `query:"facility_id"`
	SKUID      string `query:"sku_id"`
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

type OnHandStockRequest struct {
	FacilityID string `query:"facility_id"`
	SKUID      string `query:"sku_id"`
	Status     string `query:"status"`
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}

type ListStockAdjustmentRequest struct {
	FacilitySKUID string `query:"facility_sku_id" validate:"omitempty,uuid"`
	FacilityID    string `query:"facility_id" validate:"omitempty,uuid"`
	// CompanyID is only used in superadmin endpoint to filter by company.
	// For company-level endpoint, company is taken from session and this field is ignored.
	CompanyID string `query:"company_id" validate:"omitempty,uuid"`
	Page      int    `query:"page"`
	Limit     int    `query:"limit"`
}

