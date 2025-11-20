package server

import (
	"StockManagementServer/internal/config"
	permissionSeeder "StockManagementServer/internal/features/permission"
	roleSeeder "StockManagementServer/internal/features/role"
	"StockManagementServer/internal/middleware"
	"StockManagementServer/internal/routes"
	"StockManagementServer/pkg/helper"
	"context"
	"os"

	"StockManagementServer/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

var ctx = context.Background()

func StartApp() error {
	// Update Swagger host from environment variable
	if swaggerHost := os.Getenv("SWAGGER_HOST"); swaggerHost != "" {
		docs.SwaggerInfo.Host = swaggerHost
	}
	// Update Swagger base path from environment variable (optional)
	if swaggerBasePath := os.Getenv("SWAGGER_BASE_PATH"); swaggerBasePath != "" {
		docs.SwaggerInfo.BasePath = swaggerBasePath
	}

	config.InitDatabase()
	config.InitCache(ctx)
	config.InitAWS()
	app := fiber.New()

	// CORS middleware - must be before other middlewares
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "*",
		AllowCredentials: false,
	}))

	app.Use(middleware.RequestLogger())

	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(map[string]string{
			"msg": "pong!",
		})
	})

	// Swagger documentation route - HARUS didefinisikan sebelum routes.Register
	// Configure Swagger to use actual API endpoints
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	routes.Register(app)
	if err := permissionSeeder.SeedPermissions(app); err != nil {
		helper.Exception(err)
		return err
	}
	if err := roleSeeder.SeedDefaultRoles(); err != nil {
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

	return app.Listen(":" + port)
}
