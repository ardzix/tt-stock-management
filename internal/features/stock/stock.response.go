package stock

import (
	"StockManagementServer/internal/model"
	"strings"
	"time"

	"github.com/google/uuid"
)

type StockLineResponse struct {
	ID           uuid.UUID `json:"id"`
	FacilityID   uuid.UUID `json:"facility_id"`
	FacilityName string    `json:"facility_name,omitempty"`
	SKUID        uuid.UUID `json:"sku_id"`
	SKUCode      string    `json:"sku_code,omitempty"`
	SKUName      string    `json:"sku_name,omitempty"`
	Qty          float64   `json:"qty"`
	UOM          string    `json:"uom"`
	Note         string    `json:"note"`
}

type CreatedByInfo struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Name      string    `json:"name"` // Full name (first_name + last_name)
}

type StockTransactionResponse struct {
	ID            uuid.UUID           `json:"id"`
	TrxNo         string              `json:"trx_no"`
	TrxType       string              `json:"trx_type"`
	TrxDate       time.Time           `json:"trx_date"`
	ReferenceNo   string              `json:"reference_no"`
	ReferenceType string              `json:"reference_type"`
	Purpose       string              `json:"purpose"`
	Endpoint      string              `json:"endpoint"`
	VehicleID     *uuid.UUID          `json:"vehicle_id,omitempty"`
	VehicleText   string              `json:"vehicle_text,omitempty"` // Free text vehicle if vehicle_id is not provided
	VehicleInfo   *VehicleInfo         `json:"vehicle_info,omitempty"` // Vehicle details if vehicle_id is provided
	Note          string              `json:"note"`
	CreatedBy     uuid.UUID           `json:"created_by"` // Deprecated: use CreatedByInfo instead
	CreatedByInfo *CreatedByInfo      `json:"created_by_info,omitempty"` // User info who created the transaction
	CreatedAt     time.Time           `json:"created_at"`
	Lines         []StockLineResponse `json:"lines,omitempty"`
	Attachments   []StockTransactionAttachmentResponse `json:"attachments,omitempty"`
}

type VehicleInfo struct {
	ID           uuid.UUID `json:"id"`
	VehicleID    string    `json:"vehicle_id"`
	LicensePlate string    `json:"license_plate"`
	Type         string    `json:"type"`
	Capacity     float64   `json:"capacity"`
}

func ToStockTransactionResponse(st *model.StockTransaction) *StockTransactionResponse {
	resp := &StockTransactionResponse{
		ID:            st.ID,
		TrxNo:         st.TrxNo,
		TrxType:       st.TrxType,
		TrxDate:       st.TrxDate,
		ReferenceNo:   st.ReferenceNo,
		ReferenceType: st.ReferenceType,
		Purpose:       st.Purpose,
		Endpoint:      st.Endpoint,
		VehicleID:     st.VehicleID,
		VehicleText:   st.VehicleText,
		Note:          st.Note,
		CreatedBy:     st.CreatedBy,
		CreatedAt:     st.CreatedAt,
	}

	// Include created by user info if user is loaded
	if st.CreatedByUser != nil {
		name := strings.TrimSpace(st.CreatedByUser.FirstName + " " + st.CreatedByUser.LastName)
		if name == "" {
			name = st.CreatedByUser.Email
		}
		resp.CreatedByInfo = &CreatedByInfo{
			ID:        st.CreatedByUser.ID,
			Email:     st.CreatedByUser.Email,
			FirstName: st.CreatedByUser.FirstName,
			LastName:  st.CreatedByUser.LastName,
			Name:      name,
		}
	}

	// Include vehicle info if vehicle is loaded
	if st.Vehicle != nil {
		resp.VehicleInfo = &VehicleInfo{
			ID:           st.Vehicle.ID,
			VehicleID:    st.Vehicle.VehicleID,
			LicensePlate: st.Vehicle.LicensePlate,
			Type:         st.Vehicle.Type,
			Capacity:     st.Vehicle.Capacity,
		}
	}

	if len(st.Lines) > 0 {
		resp.Lines = make([]StockLineResponse, 0, len(st.Lines))
		for _, line := range st.Lines {
			lineResp := StockLineResponse{
				ID:         line.ID,
				FacilityID: line.FacilityID,
				SKUID:      line.SkuId,
				Qty:        line.Qty,
				UOM:        line.UOM,
				Note:       line.Note,
			}
			if line.Facility != nil {
				lineResp.FacilityName = line.Facility.Name
			}
			if line.SKU != nil {
				lineResp.SKUCode = line.SKU.SKUCode
				lineResp.SKUName = line.SKU.Name
			}
			resp.Lines = append(resp.Lines, lineResp)
		}
	}

	if len(st.Attachments) > 0 {
		resp.Attachments = make([]StockTransactionAttachmentResponse, 0, len(st.Attachments))
		for _, a := range st.Attachments {
			resp.Attachments = append(resp.Attachments, StockTransactionAttachmentResponse{
				ID:          a.ID,
				FileName:    a.FileName,
				FileType:    a.FileType,
				FileSize:    a.FileSize,
				StoragePath: a.StoragePath,
				StorageURL:  a.StorageURL,
				CreatedBy:   a.CreatedBy,
				CreatedAt:   a.CreatedAt,
			})
		}
	}

	return resp
}

type ListStockTransactionResponse struct {
	Data             []StockTransactionResponse `json:"data"`
	Total            int64                      `json:"total"`
	Page             int                        `json:"page"`
	Limit            int                        `json:"limit"`
	TotalPages       int                        `json:"total_pages"`
	TotalIn          float64                   `json:"total_in"`
	TotalOut         float64                   `json:"total_out"`
	TotalInHandStock float64                   `json:"total_in_hand_stock"`
}

type OnHandStockResponse struct {
	SKUCode           string     `json:"sku_code"`
	SKUName           string     `json:"sku_name"`
	Category          string     `json:"category"`
	Warehouse         string     `json:"warehouse"` // facility_name (deprecated, use facility_name)
	OnHandQty         float64    `json:"on_hand_qty"`
	UnitOfMeasure     string     `json:"unit_of_measure"` // from SKU.Unit
	MinStock          float64    `json:"min_stock"`        // low_stock_threshold
	MaxStock          float64    `json:"max_stock"`        // high_stock_threshold
	Status            string     `json:"status"`
	LastMovement      *time.Time `json:"last_movement,omitempty"` // from last stock transaction
	FacilityID        uuid.UUID  `json:"facility_id"`
	FacilityName      string     `json:"facility_name"`
	FacilitySKUID     uuid.UUID  `json:"facility_sku_id"` // Will be empty UUID if facility_sku is not assigned
	SKUID             uuid.UUID  `json:"sku_id"`
}

type ListOnHandStockResponse struct {
	Data       []OnHandStockResponse `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
}

type AdjustmentFacility struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type AdjustmentCompany struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type AdjustmentFacilitySKU struct {
	ID     uuid.UUID `json:"facility_sku_id"`
	SKUID  uuid.UUID `json:"sku_id"`
	SKUName string   `json:"name"`
}

type AdjustmentUser struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Name      string    `json:"name"` // Full name (first_name + last_name)
}

type StockAdjustmentItem struct {
	TransactionID uuid.UUID             `json:"transaction_id"`
	TrxNo         string                `json:"trx_no"`
	TrxType       string                `json:"trx_type"`
	TrxDate       time.Time             `json:"trx_date"`
	Company       *AdjustmentCompany    `json:"company,omitempty"`
	Facility      AdjustmentFacility    `json:"facility"`
	FacilitySKU   AdjustmentFacilitySKU `json:"facility_sku"`
	StockBefore   *float64              `json:"stock_before,omitempty"`
	StockAfter    *float64              `json:"stock_after,omitempty"`
	Adjustment    float64               `json:"adjustment"`
	Note          string                `json:"note"`
	CreatedBy     AdjustmentUser        `json:"created_by"`
}

type ListStockAdjustmentResponse struct {
	Data       []StockAdjustmentItem `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
}

// Attachment responses
type StockTransactionAttachmentResponse struct {
	ID          uuid.UUID `json:"id"`
	FileName    string    `json:"file_name"`
	FileType    string    `json:"file_type"`
	FileSize    int64     `json:"file_size"`
	StoragePath string    `json:"storage_path"`
	StorageURL  string    `json:"storage_url,omitempty"`
	CreatedBy   uuid.UUID `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

type StockTransactionAttachmentContent struct {
	Metadata StockTransactionAttachmentResponse `json:"metadata"`
	Content  []byte                             `json:"-"` // not JSON-encoded, used for streaming download
}