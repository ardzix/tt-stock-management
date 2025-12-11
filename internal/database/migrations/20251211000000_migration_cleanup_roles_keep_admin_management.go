package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"strings"
)

func init() {
	RegisterMigration(&gormigrate.Migration{
		ID: "20251211000000_migration_cleanup_roles_keep_admin_management",
		Migrate: func(tx *gorm.DB) error {
			// Step 1: Deduplicate and create global Admin role
			var adminRoles []struct {
				ID        uuid.UUID
				CreatedAt string
			}
			if err := tx.Table("roles").
				Where("LOWER(name) = ? AND deleted_at IS NULL", "admin").
				Order("created_at ASC").
				Find(&adminRoles).Error; err != nil {
				return err
			}

			var globalAdminRoleID uuid.UUID
			if len(adminRoles) == 0 {
				// Create global Admin role
				globalAdminRoleID = uuid.New()
				if err := tx.Exec(`
					INSERT INTO roles (id, name, company_id, created_at, updated_at)
					VALUES (?, 'Admin', NULL, NOW(), NOW())
				`, globalAdminRoleID).Error; err != nil {
					return err
				}
			} else {
				// Keep the first Admin role (oldest) as global
				globalAdminRoleID = adminRoles[0].ID
				// Update this role to be global (remove company_id)
				if err := tx.Table("roles").
					Where("id = ?", globalAdminRoleID).
					Update("company_id", nil).Error; err != nil {
					return err
				}
				// Merge all duplicate Admin roles
				if len(adminRoles) > 1 {
					for i := 1; i < len(adminRoles); i++ {
						duplicateRoleID := adminRoles[i].ID
						// Update all user_companies using duplicate role
						if err := tx.Table("user_companies").
							Where("role_id = ? AND deleted_at IS NULL", duplicateRoleID).
							Update("role_id", globalAdminRoleID).Error; err != nil {
							return err
						}
						// Soft delete duplicate role
						if err := tx.Table("roles").
							Where("id = ?", duplicateRoleID).
							Update("deleted_at", gorm.Expr("NOW()")).Error; err != nil {
							return err
						}
					}
				}
			}

			// Step 2: Deduplicate and create global Management role
			var managementRoles []struct {
				ID        uuid.UUID
				CreatedAt string
			}
			if err := tx.Table("roles").
				Where("LOWER(name) = ? AND deleted_at IS NULL", "management").
				Order("created_at ASC").
				Find(&managementRoles).Error; err != nil {
				return err
			}

			var globalManagementRoleID uuid.UUID
			if len(managementRoles) == 0 {
				// Create global Management role
				globalManagementRoleID = uuid.New()
				if err := tx.Exec(`
					INSERT INTO roles (id, name, company_id, created_at, updated_at)
					VALUES (?, 'Management', NULL, NOW(), NOW())
				`, globalManagementRoleID).Error; err != nil {
					return err
				}
			} else {
				// Keep the first Management role (oldest) as global
				globalManagementRoleID = managementRoles[0].ID
				// Update this role to be global (remove company_id)
				if err := tx.Table("roles").
					Where("id = ?", globalManagementRoleID).
					Update("company_id", nil).Error; err != nil {
					return err
				}
				// Merge all duplicate Management roles
				if len(managementRoles) > 1 {
					for i := 1; i < len(managementRoles); i++ {
						duplicateRoleID := managementRoles[i].ID
						// Update all user_companies using duplicate role
						if err := tx.Table("user_companies").
							Where("role_id = ? AND deleted_at IS NULL", duplicateRoleID).
							Update("role_id", globalManagementRoleID).Error; err != nil {
							return err
						}
						// Soft delete duplicate role
						if err := tx.Table("roles").
							Where("id = ?", duplicateRoleID).
							Update("deleted_at", gorm.Expr("NOW()")).Error; err != nil {
							return err
						}
					}
				}
			}

			// Step 3: Handle invalid roles (not Admin or Management)
			var invalidRoles []struct {
				ID   uuid.UUID
				Name string
			}
			if err := tx.Table("roles").
				Where("deleted_at IS NULL").
				Where("LOWER(name) NOT IN (?, ?)", "admin", "management").
				Find(&invalidRoles).Error; err != nil {
				return err
			}

			// Process each invalid role
			for _, role := range invalidRoles {
				roleNameLower := strings.ToLower(role.Name)
				
				// Determine target role: if role name contains "admin" or "owner", use Admin, otherwise use Management
				targetRoleID := globalManagementRoleID
				if strings.Contains(roleNameLower, "admin") || strings.Contains(roleNameLower, "owner") {
					targetRoleID = globalAdminRoleID
				}

				// Update all user_companies that use this invalid role
				if err := tx.Table("user_companies").
					Where("role_id = ? AND deleted_at IS NULL", role.ID).
					Update("role_id", targetRoleID).Error; err != nil {
					return err
				}

				// Soft delete the invalid role
				if err := tx.Table("roles").
					Where("id = ?", role.ID).
					Update("deleted_at", gorm.Expr("NOW()")).Error; err != nil {
					return err
				}
			}

			// Step 4: Make company_id nullable (if not already)
			// Check if company_id column exists and is nullable
			var isNullable bool
			if err := tx.Raw(`
				SELECT is_nullable = 'YES' 
				FROM information_schema.columns 
				WHERE table_name = 'roles' AND column_name = 'company_id'
			`).Scan(&isNullable).Error; err == nil && !isNullable {
				// Make company_id nullable
				if err := tx.Exec(`ALTER TABLE roles ALTER COLUMN company_id DROP NOT NULL`).Error; err != nil {
					// Ignore error if column doesn't have NOT NULL constraint
				}
			}

			// Step 5: Set all remaining roles company_id to NULL (make them global)
			if err := tx.Table("roles").
				Where("deleted_at IS NULL").
				Update("company_id", nil).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Rollback is not straightforward as we don't know which roles were deleted
			// This migration is one-way, so rollback is a no-op
			return nil
		},
	})
}

