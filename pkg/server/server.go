package server

import (
	"StockManagementServer/internal/config"
	roleSeeder "StockManagementServer/internal/features/role"
	"StockManagementServer/internal/middleware"
	"StockManagementServer/internal/routes"
	"StockManagementServer/pkg/helper"
	"context"
	"os"
	"strings"

	"StockManagementServer/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

var ctx = context.Background()

func StartApp() error {
	// Update Swagger host from environment variable
	swaggerHost := os.Getenv("SWAGGER_HOST")
	if swaggerHost != "" {
		// Auto-detect scheme from host if it includes protocol
		if strings.HasPrefix(swaggerHost, "https://") {
			swaggerHost = strings.TrimPrefix(swaggerHost, "https://")
			// Auto-set scheme to https if not explicitly set
			if os.Getenv("SWAGGER_SCHEMES") == "" {
				docs.SwaggerInfo.Schemes = []string{"https"}
			}
		} else if strings.HasPrefix(swaggerHost, "http://") {
			swaggerHost = strings.TrimPrefix(swaggerHost, "http://")
			// Auto-set scheme to http if not explicitly set
			if os.Getenv("SWAGGER_SCHEMES") == "" {
				docs.SwaggerInfo.Schemes = []string{"http"}
			}
		}
		docs.SwaggerInfo.Host = swaggerHost
	}
	// Update Swagger base path from environment variable (optional)
	if swaggerBasePath := os.Getenv("SWAGGER_BASE_PATH"); swaggerBasePath != "" {
		docs.SwaggerInfo.BasePath = swaggerBasePath
	}
	// Update Swagger schemes from environment variable (optional, default: http https)
	// Can be set to "http", "https", or "http,https" (comma-separated)
	// This will override auto-detected scheme from SWAGGER_HOST
	if swaggerSchemes := os.Getenv("SWAGGER_SCHEMES"); swaggerSchemes != "" {
		schemes := []string{}
		for _, scheme := range strings.Split(swaggerSchemes, ",") {
			scheme = strings.TrimSpace(scheme)
			if scheme == "http" || scheme == "https" {
				schemes = append(schemes, scheme)
			}
		}
		if len(schemes) > 0 {
			docs.SwaggerInfo.Schemes = schemes
		}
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

	// Middleware untuk rewrite path static assets Swagger
	// Swagger UI kadang memanggil /swagger/swagger-ui.css padahal seharusnya /swagger/static/swagger-ui.css
	// Hanya berlaku untuk request ke /swagger/*
	app.Use("/swagger", func(c *fiber.Ctx) error {
		path := c.Path()
		// Jika request ke /swagger/swagger-ui.* tapi bukan /swagger/static/*, rewrite ke /swagger/static/*
		if strings.HasPrefix(path, "/swagger/swagger-ui") && !strings.HasPrefix(path, "/swagger/static/") {
			// Extract filename dari path
			filename := strings.TrimPrefix(path, "/swagger/")
			// Rewrite ke /swagger/static/filename
			c.Path("/swagger/static/" + filename)
		}
		return c.Next()
	})

	// Swagger documentation route - HARUS didefinisikan sebelum routes.Register
	// Configure Swagger to use actual API endpoints
	// Menggunakan All() untuk menangani semua HTTP methods (GET, POST, etc) untuk static assets
	app.All("/swagger/*", fiberSwagger.WrapHandler)

	routes.Register(app)
	// Permission seeder disabled - using role-based authorization only
	// if err := permissionSeeder.SeedPermissions(app); err != nil {
	// 	helper.Exception(err)
	// 	return err
	// }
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
