package database

import (
	roleFeature "StockManagementServer/internal/features/role"
	"StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/model"
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func init() {
	RegisterSeeder(Seeder{
		Name: "initialSeed",
		Run: func(tx *gorm.DB) error {
			// Generate Permissions
			permission.SeedPermissions(&fiber.App{})

			// Generate Company
			company := model.Company{
				Name: "TransTRACK",
			}
			tx.FirstOrCreate(&company)

			// Note: Role-based authorization is used instead of permission-based
			// Roles are seeded per company via role.SeedRolesForCompany
			// No need to assign permissions to roles here

			// Seed roles for company (Admin, Management)
			if err := roleFeature.SeedRolesForCompany(company.ID); err != nil {
				log.Printf("❌ Failed to seed roles: %v", err)
				return err
			}

			// Get Admin role for the company
			var adminRole model.Role
			if err := tx.Where("company_id = ? AND LOWER(name) = ?", company.ID, "admin").First(&adminRole).Error; err != nil {
				log.Printf("❌ Failed to find Admin role: %v", err)
				return err
			}

			// Generate User
			pw, _ := bcrypt.GenerateFromPassword([]byte("Password123@"), bcrypt.DefaultCost)
			user := model.User{
				Email:     "admin@transtrack.co",
				FirstName: "Admin",
				LastName:  "Master",
				Password:  string(pw),
				RoleID:    adminRole.ID,
				CompanyID: company.ID,
			}

			tx.FirstOrCreate(&user)

			// Create user_company entry
			var userCompany model.UserCompany
			if err := tx.Where("user_id = ? AND company_id = ?", user.ID, company.ID).First(&userCompany).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					userCompany = model.UserCompany{
						UserID:    user.ID,
						CompanyID: company.ID,
						RoleID:    adminRole.ID,
						IsDefault: true,
					}
					if err := tx.Create(&userCompany).Error; err != nil {
						log.Printf("❌ Failed to create user_company: %v", err)
						return err
					}
				} else {
					log.Printf("❌ Error checking user_company: %v", err)
					return err
				}
			}

			log.Println("✅ Initial Seeder, seeded successfully")
			return nil
		},
	})
}
