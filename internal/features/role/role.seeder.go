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
	"Owner",
	"Administrator",
	"Operator",
}

func SeedRolesForCompany(companyID uuid.UUID) error {
	if companyID == uuid.Nil {
		fmt.Println("Skipping role seeding: companyID is empty")
		return nil
	}

	db := config.GetDBConnection()
	fmt.Printf("Seeding Roles for company %s...\n", companyID.String())

	for _, roleName := range defaultRoles {
		existing := model.Role{}
		query := db.Where("LOWER(name) = ?", strings.ToLower(roleName)).Where("company_id = ?", companyID)
		err := query.First(&existing).Error

		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			role := model.Role{
				ID:        uuid.New(),
				Name:      roleName,
				CompanyID: companyID,
			}
			if err := db.Create(&role).Error; err != nil {
				helper.Exception(err)
				return err
			}
		case err != nil:
			helper.Exception(err)
			return err
		default:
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

func SeedDefaultRoles() error {
	db := config.GetDBConnection()

	var companies []model.Company
	if err := db.Select("id").Find(&companies).Error; err != nil {
		helper.Exception(err)
		return err
	}

	if len(companies) == 0 {
		fmt.Println("No companies found. Skipping role seeding.")
		return nil
	}

	for _, company := range companies {
		if err := SeedRolesForCompany(company.ID); err != nil {
			return err
		}
	}

	fmt.Println("Role seeding completed for all companies.")
	return nil
}
