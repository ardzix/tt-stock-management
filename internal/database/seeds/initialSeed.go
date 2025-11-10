package database

import (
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

			// Generate Role
			role := model.Role{
				Name:      "Super Admin",
				CompanyID: company.ID,
			}
			tx.FirstOrCreate(&role)

			// Attach Permission to role
			rootPermission := []model.Permission{}
			tx.Where("permissions.group IN (?)", []string{"Companies", "Roles", "Users", "Auth", "Permissions"}).Find(&rootPermission)
			for _, rp := range rootPermission {
				lookup := model.RolePermission{}
				err := tx.Where("role_id = ? and permission_id = ?", role.ID, rp.ID).First(&lookup).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					tx.Create(&model.RolePermission{RoleID: role.ID, PermissionID: rp.ID})
				}
			}

			// Generate User
			pw, _ := bcrypt.GenerateFromPassword([]byte("Password123@"), bcrypt.DefaultCost)
			user := model.User{
				Email:     "admin@transtrack.co",
				FirstName: "Admin",
				LastName:  "Master",
				Password:  string(pw),
				RoleID:    role.ID,
				CompanyID: company.ID,
			}

			tx.FirstOrCreate(&user)

			log.Println("✅ Initial Seeder, seeded successfully")
			return nil
		},
	})
}
