package role

import (
	"errors"
	"fmt"

	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var defaultRoles = []string{
	"Owner",
	"Administrator",
	"Operator",
}

func SeedDefaultRoles() error {
	fmt.Println("Seeding Roles...")
	db := config.GetDBConnection()

	for _, roleName := range defaultRoles {
		existing := model.Role{}
		err := db.Where("name = ? AND (company_id = ? OR company_id IS NULL)", roleName, uuid.Nil).First(&existing).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			role := model.Role{
				ID:        uuid.New(),
				Name:      roleName,
				CompanyID: uuid.Nil,
			}
			if err := db.Create(&role).Error; err != nil {
				helper.Exception(err)
				return err
			}
		case err != nil:
			helper.Exception(err)
			return err
		default:
			// Role already exists, ensure the name stays updated
			existing.Name = roleName
			if err := db.Save(&existing).Error; err != nil {
				helper.Exception(err)
				return err
			}
		}
	}

	fmt.Println("Role seeding completed...")
	return nil
}
