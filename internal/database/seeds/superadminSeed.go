package database

import (
	"StockManagementServer/internal/model"
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func init() {
	RegisterSeeder(Seeder{
		Name: "superadminSeed",
		Run: func(tx *gorm.DB) error {
			// Generate Superadmin User
			// Password: SuperAdmin123@
			pw, _ := bcrypt.GenerateFromPassword([]byte("SuperAdmin123@"), bcrypt.DefaultCost)
			
			// Get first company (required for user_company association)
			var company model.Company
			if err := tx.First(&company).Error; err != nil {
				log.Printf("❌ No company found. Please run initialSeed first: %v", err)
				return err
			}

			// Find Super Admin role for this company, or use the first role available
			var role model.Role
			if err := tx.Where("company_id = ? AND LOWER(name) = ?", company.ID, "super admin").First(&role).Error; err != nil {
				// If Super Admin role doesn't exist, get the first role for this company
				if err := tx.Where("company_id = ?", company.ID).First(&role).Error; err != nil {
					log.Printf("❌ No role found for company. Please run initialSeed first: %v", err)
					return err
				}
			}

			// Check if user already exists
			existingUser := model.User{}
			err := tx.Where("email = ?", "superadmin@transtrack.co").First(&existingUser).Error
			if err == nil {
				// User exists, update to ensure IsSuperadmin is true
				existingUser.IsSuperadmin = true
				existingUser.Password = string(pw) // Update password in case it changed
				if err := tx.Save(&existingUser).Error; err != nil {
					log.Printf("❌ Failed to update superadmin user: %v", err)
					return err
				}

				// Check if user_company entry exists
				var userCompany model.UserCompany
				if err := tx.Where("user_id = ? AND company_id = ?", existingUser.ID, company.ID).First(&userCompany).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						// Create user_company entry if it doesn't exist
						userCompany = model.UserCompany{
							UserID:    existingUser.ID,
							CompanyID: company.ID,
							RoleID:    role.ID,
							IsDefault: true,
						}
						if err := tx.Create(&userCompany).Error; err != nil {
							log.Printf("❌ Failed to create user_company entry: %v", err)
							return err
						}
						log.Println("✅ User company association created")
					} else {
						log.Printf("❌ Error checking user_company: %v", err)
						return err
					}
				} else {
					// Update existing entry to ensure is_default is true
					userCompany.IsDefault = true
					userCompany.RoleID = role.ID
					if err := tx.Save(&userCompany).Error; err != nil {
						log.Printf("❌ Failed to update user_company entry: %v", err)
						return err
					}
					log.Println("✅ User company association updated")
				}

				log.Println("✅ Superadmin user updated successfully")
				return nil
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Printf("❌ Error checking superadmin user: %v", err)
				return err
			}

			// User doesn't exist, create new
			// Create user with valid company and role (though superadmin doesn't need them)
			user := model.User{
				Email:        "superadmin@transtrack.co",
				FirstName:    "Super",
				LastName:     "Admin",
				Password:     string(pw),
				IsSuperadmin: true,
				RoleID:       role.ID,
				CompanyID:    company.ID,
			}
			if err := tx.Create(&user).Error; err != nil {
				log.Printf("❌ Failed to create superadmin user: %v", err)
				return err
			}

			// Create user_company entry for login flow
			userCompany := model.UserCompany{
				UserID:    user.ID,
				CompanyID: company.ID,
				RoleID:    role.ID,
				IsDefault: true,
			}
			if err := tx.Create(&userCompany).Error; err != nil {
				log.Printf("❌ Failed to create user_company entry: %v", err)
				return err
			}

			log.Println("✅ Superadmin user created successfully with company association")

			return nil
		},
	})
}

