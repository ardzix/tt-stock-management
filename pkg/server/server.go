package server

import (
	"StockManagementServer/internal/config"
	seeder "StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/middleware"
	"StockManagementServer/internal/routes"
	"StockManagementServer/pkg/helper"
	"context"
	"fmt"
	"os"

	_ "StockManagementServer/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	fiberSwagger "github.com/swaggo/fiber-swagger"
)

var ctx = context.Background()

func StartApp() error {
	config.InitDatabase()
	config.InitCache(ctx)
	config.InitAWS()
	app := fiber.New()
	app.Use(
		cors.New(cors.Config{
			AllowOrigins: "*",
			AllowHeaders: "*",
			AllowMethods: "*",
		}),
	)

	app.Use(middleware.RequestLogger())

	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(map[string]string{
			"msg": "pong!",
		})
	})

	// Swagger documentation route
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	routes.Register(app)
	err := seeder.SeedPermissions(app)
	if err != nil {
		helper.Exception(err)
		return err
	}

	// if err := scheduler.Register(); err != nil {
	// 	helper.Exception(err)
	// 	return err
	// }

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "9000"
	}

	fmt.Println("Server running on port " + port)
	return app.Listen(":" + port)
}
