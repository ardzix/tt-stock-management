package database

import (
	"StockManagementServer/internal/model"
	"errors"
	"log"
	"time"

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

			// Check if user already exists
			existingUser := model.User{}
			err := tx.Where("email = ?", "superadmin@transtrack.co").First(&existingUser).Error
			if err == nil {
				// User exists, update to ensure IsSuperadmin is true
				existingUser.IsSuperadmin = true
				existingUser.Password = string(pw) // Update password in case it changed
				if err := tx.Model(&existingUser).Updates(map[string]interface{}{
					"password":      existingUser.Password,
					"is_superadmin": true,
				}).Error; err != nil {
					log.Printf("❌ Failed to update superadmin user: %v", err)
					return err
				}

				log.Println("✅ Superadmin user updated successfully")
				return nil
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Printf("❌ Error checking superadmin user: %v", err)
				return err
			}

			// User doesn't exist, create new (superadmin standalone, no company/role)
			user := model.User{
				Email:        "superadmin@transtrack.co",
				FirstName:    "Super",
				LastName:     "Admin",
				Password:     string(pw),
				IsSuperadmin: true,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			// Avoid inserting deprecated FK fields (RoleID, CompanyID)
			if err := tx.Select("id", "email", "password", "first_name", "last_name", "is_superadmin", "created_at", "updated_at").
				Create(&user).Error; err != nil {
				log.Printf("❌ Failed to create superadmin user: %v", err)
				return err
			}

			log.Println("✅ Superadmin user created successfully (global, no company association)")

			return nil
		},
	})
}

