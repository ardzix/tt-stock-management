package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	TrxTypeIn        = "IN"
	TrxTypeOut       = "OUT"
	TrxTypeAdjustIn  = "ADJUST_IN"
	TrxTypeAdjustOut = "ADJUST_OUT"
)

type StockTransaction struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	CompanyID      uuid.UUID      `gorm:"type:uuid;not null;index:idx_stock_trx_company" json:"company_id"`
	TrxNo          string         `gorm:"type:varchar(100);not null" json:"trx_no"`
	TrxType        string         `gorm:"type:varchar(20);not null" json:"trx_type"` // IN, OUT, ADJUST_IN, ADJUST_OUT
	TrxDate        time.Time      `gorm:"type:date;not null;index:idx_stock_trx_date" json:"trx_date"`
	ReferenceNo    string         `gorm:"type:varchar(100)" json:"reference_no"`
	ReferenceType  string         `gorm:"type:varchar(50)" json:"reference_type"`
	Purpose        string         `gorm:"type:varchar(50)" json:"purpose"` // Sparepart, Transfer, Consumption, Other
	Endpoint       string         `gorm:"type:text" json:"endpoint"`       // Free text
	VehicleID      *uuid.UUID     `gorm:"type:uuid;index" json:"vehicle_id,omitempty"` // Optional vehicle reference (FK to vehicles table)
	VehicleText    string         `gorm:"type:varchar(255)" json:"vehicle_text,omitempty"` // Optional vehicle text (free text alternative)
	Note           string         `gorm:"type:text" json:"note"`
	IdempotencyKey string         `gorm:"type:varchar(100);index" json:"idempotency_key,omitempty"`
	CreatedBy      uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Lines       []StockTransactionLine      `gorm:"foreignKey:TransactionID" json:"lines,omitempty"`
	Vehicle     *Vehicle                    `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	Attachments []StockTransactionAttachment `gorm:"foreignKey:TransactionID" json:"attachments,omitempty"`
	CreatedByUser *User                     `gorm:"foreignKey:CreatedBy;references:ID" json:"created_by_user,omitempty"`
}

func (st *StockTransaction) BeforeCreate(tx *gorm.DB) error {
	if st.ID == uuid.Nil {
		st.ID = uuid.New()
	}
	return nil
}

func (StockTransaction) TableName() string {
	return "stock_transactions"
}
