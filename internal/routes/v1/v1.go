package routes_api

import (
	"StockManagementServer/internal/features/auth"
	"StockManagementServer/internal/features/company"
	"StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/features/role"
	"StockManagementServer/internal/features/user"
	"StockManagementServer/internal/middleware"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func RouteV1(r fiber.Router) {
	routeV1 := r.Group("/v1")
	loginLimiter := limiter.New(limiter.Config{
		Max:          5,
		Expiration:   5 * time.Minute,
		LimitReached: middleware.LimitReachedMiddleware,
		KeyGenerator: func(c *fiber.Ctx) string {
			ip := c.IP()
			userAgent := c.Get("User-Agent")
			return ip + ":" + userAgent
		},
		SkipSuccessfulRequests: true,
	})

	routeV1.Post("/auth/register", auth.NewAuthHandler().Register)
	routeV1.Post("/auth/login", loginLimiter, auth.NewAuthHandler().Login)
	routeV1.Post("/auth/refresh-token", loginLimiter, auth.NewAuthHandler().RefreshToken)

	authRoute := routeV1.Use(middleware.AuthMiddleware)
	authRoute.Get("/auth/session", auth.NewAuthHandler().GetSession)
	authRoute.Put("/auth/password", auth.NewAuthHandler().UpdatePassword)

	authRoute.Get("/users", user.NewUserHandler().Index)
	authRoute.Get("/users/:id", user.NewUserHandler().Show)
	authRoute.Post("/users", user.NewUserHandler().Store)
	authRoute.Put("/users/:id", user.NewUserHandler().Update)
	authRoute.Delete("/users/:id", user.NewUserHandler().Delete)

	authRoute.Get("/permissions", permission.NewPermissionHandler().Index)
	authRoute.Post("/permissions", permission.NewPermissionHandler().Store)

	authRoute.Get("/roles", role.NewRoleHandler().Index)
	authRoute.Get("/roles/:id", role.NewRoleHandler().Show)
	authRoute.Post("/roles", role.NewRoleHandler().Store)
	authRoute.Put("/roles/:id", role.NewRoleHandler().Update)
	authRoute.Delete("/roles/:id", role.NewRoleHandler().Delete)

	authRoute.Get("/companies", company.NewCompanyHandler().Index)
	authRoute.Get("/companies/:id", company.NewCompanyHandler().Show)
	authRoute.Post("/companies", company.NewCompanyHandler().Store)
	authRoute.Put("/companies/:id", company.NewCompanyHandler().Update)
	authRoute.Delete("/companies/:id", company.NewCompanyHandler().Delete)
}
