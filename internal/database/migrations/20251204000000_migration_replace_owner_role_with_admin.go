package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251204000000_migration_replace_owner_role_with_admin",
		Migrate: func(tx *gorm.DB) error {
			// Get all companies
			var companyIDs []uuid.UUID
			if err := tx.Table("companies").Where("deleted_at IS NULL").Pluck("id", &companyIDs).Error; err != nil {
				return err
			}

			// For each company, replace Owner role with Admin role in user_companies
			for _, companyID := range companyIDs {
				// Find Owner role for this company
				var ownerRole struct {
					ID uuid.UUID
				}
				if err := tx.Table("roles").
					Where("company_id = ? AND name = ? AND deleted_at IS NULL", companyID, "Owner").
					First(&ownerRole).Error; err != nil {
					// If Owner role doesn't exist for this company, skip
					if err == gorm.ErrRecordNotFound {
						continue
					}
					return err
				}

				// Find Admin role for this company
				var adminRole struct {
					ID uuid.UUID
				}
				if err := tx.Table("roles").
					Where("company_id = ? AND name = ? AND deleted_at IS NULL", companyID, "Admin").
					First(&adminRole).Error; err != nil {
					// If Admin role doesn't exist, skip this company
					if err == gorm.ErrRecordNotFound {
						continue
					}
					return err
				}

				// Update all user_companies that have Owner role to Admin role
				if err := tx.Table("user_companies").
					Where("company_id = ? AND role_id = ? AND deleted_at IS NULL", companyID, ownerRole.ID).
					Update("role_id", adminRole.ID).Error; err != nil {
					return err
				}
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Rollback is not straightforward as we don't know which users originally had Owner role
			// This migration is one-way, so rollback is a no-op
			// If needed, you would need to track the original role_id before migration
			return nil
		},
	})
}
