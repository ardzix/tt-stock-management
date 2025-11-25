package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Vehicle struct {
	ID           string  `gorm:"type:uuid;primary_key"`
	CompanyID    string  `gorm:"type:uuid;not null;index:idx_vehicle_company"`
	FacilityID   string  `gorm:"type:uuid;not null;index:idx_vehicle_facility"`
	VehicleID    string  `gorm:"type:varchar(100);not null"`
	LicensePlate string  `gorm:"type:varchar(50);not null"`
	Type         string  `gorm:"type:varchar(20);not null"`
	Capacity     float64 `gorm:"type:decimal(15,2);default:0"`
	Status       string  `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt    string  `gorm:"type:timestamptz"`
	UpdatedAt    string  `gorm:"type:timestamptz"`
	DeletedAt    string  `gorm:"type:timestamptz;index"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251125101600_migration_create_vehicles_table",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Vehicle{}); err != nil {
				return err
			}
			
			// Add unique constraint for company_id + vehicle_id
			if err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_vehicles_unique_vehicle_id ON vehicles(company_id, vehicle_id) WHERE deleted_at IS NULL").Error; err != nil {
				return err
			}
			
			// Add unique constraint for company_id + license_plate
			if err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_vehicles_unique_license_plate ON vehicles(company_id, license_plate) WHERE deleted_at IS NULL").Error; err != nil {
				return err
			}
			
			// Add foreign key constraint to facilities
			return tx.Exec("ALTER TABLE vehicles ADD CONSTRAINT fk_vehicles_facility FOREIGN KEY (facility_id) REFERENCES facilities(id) ON DELETE CASCADE").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("vehicles")
		},
	})
}

