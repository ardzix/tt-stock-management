package database

import (
	"fmt"
	"strings"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251211120000_migration_force_cleanup_roles_to_2_global",
		Migrate: func(tx *gorm.DB) error {
			fmt.Println("Running migration: 20251211120000_migration_force_cleanup_roles_to_2_global")

			// Step 1: Get all Admin roles (including soft-deleted ones to be thorough)
			var allAdminRoles []struct {
				ID        uuid.UUID
				CreatedAt string
			}
			if err := tx.Table("roles").
				Where("LOWER(name) = ?", "admin").
				Order("created_at ASC").
				Find(&allAdminRoles).Error; err != nil {
				return fmt.Errorf("failed to get Admin roles: %w", err)
			}

			// Step 2: Get all Management roles
			var allManagementRoles []struct {
				ID        uuid.UUID
				CreatedAt string
			}
			if err := tx.Table("roles").
				Where("LOWER(name) = ?", "management").
				Order("created_at ASC").
				Find(&allManagementRoles).Error; err != nil {
				return fmt.Errorf("failed to get Management roles: %w", err)
			}

			// Step 3: Determine primary Admin role (keep the oldest one)
			var globalAdminRoleID uuid.UUID
			if len(allAdminRoles) == 0 {
				// Create new Admin role if none exists
				globalAdminRoleID = uuid.New()
				if err := tx.Exec(`
					INSERT INTO roles (id, name, company_id, created_at, updated_at, deleted_at)
					VALUES (?, 'Admin', NULL, NOW(), NOW(), NULL)
				`, globalAdminRoleID).Error; err != nil {
					return fmt.Errorf("failed to create Admin role: %w", err)
				}
				fmt.Printf("✅ Created new Admin role: %s\n", globalAdminRoleID.String())
			} else {
				// Use the oldest Admin role
				globalAdminRoleID = allAdminRoles[0].ID
				fmt.Printf("✅ Using existing Admin role: %s\n", globalAdminRoleID.String())

				// Update this role to be global and active
				if err := tx.Table("roles").
					Where("id = ?", globalAdminRoleID).
					Updates(map[string]interface{}{
						"company_id": nil,
						"deleted_at": nil,
						"name":       "Admin",
					}).Error; err != nil {
					return fmt.Errorf("failed to update Admin role: %w", err)
				}

				// Merge all other Admin roles into the primary one
				for i := 1; i < len(allAdminRoles); i++ {
					duplicateRoleID := allAdminRoles[i].ID
					fmt.Printf("🔄 Merging duplicate Admin role %s into %s\n", duplicateRoleID.String(), globalAdminRoleID.String())

					// Update all user_companies using duplicate role
					result := tx.Table("user_companies").
						Where("role_id = ?", duplicateRoleID).
						Update("role_id", globalAdminRoleID)
					if result.Error != nil {
						return fmt.Errorf("failed to update user_companies for Admin role %s: %w", duplicateRoleID, result.Error)
					}
					if result.RowsAffected > 0 {
						fmt.Printf("   Updated %d user_companies entries\n", result.RowsAffected)
					}

					// Hard delete duplicate role (not soft delete, to ensure cleanup)
					if err := tx.Exec("DELETE FROM roles WHERE id = ?", duplicateRoleID).Error; err != nil {
						return fmt.Errorf("failed to delete duplicate Admin role %s: %w", duplicateRoleID, err)
					}
					fmt.Printf("   ✅ Deleted duplicate Admin role %s\n", duplicateRoleID.String())
				}
			}

			// Step 4: Determine primary Management role (keep the oldest one)
			var globalManagementRoleID uuid.UUID
			if len(allManagementRoles) == 0 {
				// Create new Management role if none exists
				globalManagementRoleID = uuid.New()
				if err := tx.Exec(`
					INSERT INTO roles (id, name, company_id, created_at, updated_at, deleted_at)
					VALUES (?, 'Management', NULL, NOW(), NOW(), NULL)
				`, globalManagementRoleID).Error; err != nil {
					return fmt.Errorf("failed to create Management role: %w", err)
				}
				fmt.Printf("✅ Created new Management role: %s\n", globalManagementRoleID.String())
			} else {
				// Use the oldest Management role
				globalManagementRoleID = allManagementRoles[0].ID
				fmt.Printf("✅ Using existing Management role: %s\n", globalManagementRoleID.String())

				// Update this role to be global and active
				if err := tx.Table("roles").
					Where("id = ?", globalManagementRoleID).
					Updates(map[string]interface{}{
						"company_id": nil,
						"deleted_at": nil,
						"name":       "Management",
					}).Error; err != nil {
					return fmt.Errorf("failed to update Management role: %w", err)
				}

				// Merge all other Management roles into the primary one
				for i := 1; i < len(allManagementRoles); i++ {
					duplicateRoleID := allManagementRoles[i].ID
					fmt.Printf("🔄 Merging duplicate Management role %s into %s\n", duplicateRoleID.String(), globalManagementRoleID.String())

					// Update all user_companies using duplicate role
					result := tx.Table("user_companies").
						Where("role_id = ?", duplicateRoleID).
						Update("role_id", globalManagementRoleID)
					if result.Error != nil {
						return fmt.Errorf("failed to update user_companies for Management role %s: %w", duplicateRoleID, result.Error)
					}
					if result.RowsAffected > 0 {
						fmt.Printf("   Updated %d user_companies entries\n", result.RowsAffected)
					}

					// Hard delete duplicate role
					if err := tx.Exec("DELETE FROM roles WHERE id = ?", duplicateRoleID).Error; err != nil {
						return fmt.Errorf("failed to delete duplicate Management role %s: %w", duplicateRoleID, err)
					}
					fmt.Printf("   ✅ Deleted duplicate Management role %s\n", duplicateRoleID.String())
				}
			}

			// Step 5: Handle any remaining invalid roles (not Admin or Management)
			var remainingRoles []struct {
				ID   uuid.UUID
				Name string
			}
			if err := tx.Table("roles").
				Where("id NOT IN (?, ?)", globalAdminRoleID, globalManagementRoleID).
				Find(&remainingRoles).Error; err != nil {
				return fmt.Errorf("failed to get remaining roles: %w", err)
			}

			if len(remainingRoles) > 0 {
				fmt.Printf("🔄 Found %d invalid roles to migrate\n", len(remainingRoles))
				for _, role := range remainingRoles {
					fmt.Printf("   Processing invalid role: %s (%s)\n", role.Name, role.ID.String())

					// Determine target role: if name contains "admin" or "owner", use Admin, otherwise use Management
					targetRoleID := globalManagementRoleID
					roleNameLower := strings.ToLower(role.Name)
					if strings.Contains(roleNameLower, "admin") || strings.Contains(roleNameLower, "owner") {
						targetRoleID = globalAdminRoleID
					}

					// Update all user_companies that use this invalid role
					result := tx.Table("user_companies").
						Where("role_id = ?", role.ID).
						Update("role_id", targetRoleID)
					if result.Error != nil {
						return fmt.Errorf("failed to update user_companies for invalid role %s: %w", role.ID, result.Error)
					}
					if result.RowsAffected > 0 {
						fmt.Printf("   Updated %d user_companies entries to role %s\n", result.RowsAffected, targetRoleID.String())
					}

					// Hard delete the invalid role
					if err := tx.Exec("DELETE FROM roles WHERE id = ?", role.ID).Error; err != nil {
						return fmt.Errorf("failed to delete invalid role %s: %w", role.ID, err)
					}
					fmt.Printf("   ✅ Deleted invalid role %s\n", role.ID.String())
				}
			}

			// Step 6: Verify final state - should only have 2 roles
			var finalCount int64
			if err := tx.Table("roles").Count(&finalCount).Error; err != nil {
				return fmt.Errorf("failed to count final roles: %w", err)
			}

			fmt.Printf("✅ Migration completed. Final role count: %d (should be 2)\n", finalCount)
			if finalCount != 2 {
				fmt.Printf("⚠️  Warning: Expected 2 roles but found %d\n", finalCount)
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Rollback is not possible as we hard-deleted roles
			fmt.Println("Rollback for 20251211120000_migration_force_cleanup_roles_to_2_global is not supported (hard deletes were performed).")
			return nil
		},
	})
}

