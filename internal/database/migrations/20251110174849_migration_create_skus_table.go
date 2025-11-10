package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type SKU struct {
	ID          string `gorm:"type:uuid;primary_key"`
	SKUCode     string `gorm:"type:varchar(100);not null;uniqueIndex"`
	Name        string `gorm:"type:varchar(255);not null"`
	Description string `gorm:"type:text"`
	Unit        string `gorm:"type:varchar(50);not null"`
	Status      string `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt   string `gorm:"type:timestamptz"`
	UpdatedAt   string `gorm:"type:timestamptz"`
	DeletedAt   string `gorm:"type:timestamptz;index"`
}

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251110174849_migration_create_skus_table",
		Migrate: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&SKU{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable("skus")
		},
	})
}
