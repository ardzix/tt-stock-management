package role

import (
	"errors"
	"fmt"
	"strings"

	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var defaultRoles = []string{
	"Admin",
	"Management",
}

// SeedRolesForCompany is deprecated - roles are now global
// Kept for backward compatibility but will create global roles
func SeedRolesForCompany(companyID uuid.UUID) error {
	// Roles are now global, so we just seed global roles
	return SeedGlobalRoles()
}

// SeedGlobalRoles creates global Admin and Management roles (reference only)
func SeedGlobalRoles() error {
	db := config.GetDBConnection()
	fmt.Println("Seeding global roles (Admin, Management)...")

	for _, roleName := range defaultRoles {
		existing := model.Role{}
		// Check if global role exists (company_id is NULL)
		query := db.Where("LOWER(name) = ? AND company_id IS NULL", strings.ToLower(roleName))
		err := query.First(&existing).Error

		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			role := model.Role{
				ID:        uuid.New(),
				Name:      roleName,
				CompanyID: nil, // Global role, no company_id
			}
			if err := db.Create(&role).Error; err != nil {
				helper.Exception(err)
				return err
			}
			fmt.Printf("✅ Created global role: %s\n", roleName)
		case err != nil:
			helper.Exception(err)
			return err
		default:
			// Role already exists, ensure it's global
			if existing.CompanyID != nil {
				existing.CompanyID = nil
				if err := db.Save(&existing).Error; err != nil {
					helper.Exception(err)
					return err
				}
				fmt.Printf("✅ Updated role %s to global\n", roleName)
			}
		}
	}

	fmt.Println("✅ Global role seeding completed.")
	return nil
}

// SeedDefaultRoles seeds global roles for all companies (now just creates 2 global roles)
func SeedDefaultRoles() error {
	return SeedGlobalRoles()
}
