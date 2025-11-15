package permission

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/lang"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func SeedPermissions(app *fiber.App) error {
	fmt.Println("Seeding Permission...")
	routes := app.GetRoutes()

	allowedMethods := map[string]bool{
		"GET":    true,
		"POST":   true,
		"PUT":    true,
		"DELETE": true,
	}

	db := config.GetDBConnection()

	for _, route := range routes {
		if !allowedMethods[route.Method] {
			continue
		}

		method := strings.ToLower(route.Method)
		group, key := TransformPathToPermission(method, route.Path)

		perm := model.Permission{
			ID:    uuid.New(),
			Name:  lang.TranslateEn(key),
			Key:   key,
			Group: helper.Capitalize(strings.ReplaceAll(group, "-", " ")),
		}

		if key != "" {
			finder := model.Permission{}
			findResult := db.Where("key = ?", key).First(&finder)
			if findResult.Error == gorm.ErrRecordNotFound {
				err := db.Create(&perm).Error
				if err != nil {
					helper.Exception(err)
					return err
				}
			} else {
				perm.ID = finder.ID
				err := db.Save(&perm).Error
				if err != nil {
					helper.Exception(err)
					return err
				}
			}

		}
	}

	// Read Ignored Or Add Custom Permission;
	// File source: ./ignore-permission
	// Define Type with one of:
	// - exception: remove permission
	// - addition: add permission

	file, err := os.Open("./.ignore-permission")
	if err != nil {
		// File is optional, if it doesn't exist, skip custom permissions
		if os.IsNotExist(err) {
			fmt.Println("No .ignore-permission file found, skipping custom permissions...")
			fmt.Println("Seeding Completed...")
			return nil
		}
		helper.Exception(err)
		return err
	}

	defer file.Close()

	var rules []map[string]string

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&rules)
	if err != nil {
		helper.Exception(err)
		return err
	}

	for _, value := range rules {
		group, key := TransformPathToPermission(strings.ToLower(value["method"]), value["path"])
		finder := model.Permission{}
		if value["type"] == "exception" {
			db.Where("key = ?", key).First(&finder)

			if finder.Key == key {
				db.Delete(&finder)
			}
			finder = model.Permission{}
		} else {
			db.Where("key = ?", key).First(&finder)
			if finder.ID.String() == "00000000-0000-0000-0000-000000000000" {
				db.Create(&model.Permission{
					ID:    uuid.New(),
					Name:  lang.TranslateEn(key),
					Key:   key,
					Group: group,
				})
			}
		}

	}

	fmt.Println("Seeding Completed...")

	return nil
}

func TransformPathToPermission(method, path string) (group string, key string) {
	group = ""
	key = ""
	parts := strings.Split(path, "/v1/")
	if len(parts) < 2 {
		return
	}

	subParts := strings.Split(parts[1], "/")
	firstPart := subParts[0]

	remainingPart := strings.Join(subParts[1:], "/")
	remainingPart = strings.ReplaceAll(remainingPart, ":", "/")
	remainingPart = strings.ReplaceAll(remainingPart, "/", "-")

	key = fmt.Sprintf("%s@%s%s", firstPart, method, remainingPart)
	group = firstPart

	return
}
