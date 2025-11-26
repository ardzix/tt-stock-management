package routes_api

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/features/auth"
	"StockManagementServer/internal/features/company"
	"StockManagementServer/internal/features/company_invitation"
	"StockManagementServer/internal/features/dashboard"
	"StockManagementServer/internal/features/facility"
	"StockManagementServer/internal/features/facility_sku"
	importdata "StockManagementServer/internal/features/import"
	"StockManagementServer/internal/features/permission"
	"StockManagementServer/internal/features/role"
	"StockManagementServer/internal/features/sku"
	"StockManagementServer/internal/features/stock"
	"StockManagementServer/internal/features/superadmin"
	"StockManagementServer/internal/features/user"
	"StockManagementServer/internal/features/user_company"
	"StockManagementServer/internal/features/vehicle"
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

	// Public GET endpoints for companies and roles (needed for registration)
	routeV1.Get("/companies", company.NewCompanyHandler().Index)
	routeV1.Get("/roles", role.NewRoleHandler().Index)

	authRoute := routeV1.Use(middleware.AuthMiddleware)
	authRoute.Get("/auth/session", auth.NewAuthHandler().GetSession)
	authRoute.Put("/auth/password", auth.NewAuthHandler().UpdatePassword)

	// User Company routes (multi-company management)
	userCompanyHandler := user_company.NewUserCompanyHandler()
	authRoute.Get("/user/companies", userCompanyHandler.GetMyCompanies)
	authRoute.Post("/user/companies/switch", userCompanyHandler.SwitchCompany)

	// Company Invitation routes
	invitationHandler := company_invitation.NewCompanyInvitationHandler()
	authRoute.Post("/invitations", invitationHandler.CreateInvitation)
	authRoute.Get("/invitations", invitationHandler.GetCompanyInvitations)
	authRoute.Get("/invitations/my", invitationHandler.GetMyInvitations)
	authRoute.Post("/invitations/accept", invitationHandler.AcceptInvitation)
	authRoute.Post("/invitations/:id/cancel", invitationHandler.CancelInvitation)

	authRoute.Get("/users", user.NewUserHandler().Index)
	authRoute.Get("/users/:id", user.NewUserHandler().Show)
	authRoute.Post("/users", user.NewUserHandler().Store)
	authRoute.Put("/users/:id", user.NewUserHandler().Update)
	authRoute.Delete("/users/:id", user.NewUserHandler().Delete)

	authRoute.Get("/permissions", permission.NewPermissionHandler().Index)
	authRoute.Post("/permissions", permission.NewPermissionHandler().Store)

	authRoute.Get("/roles/:id", role.NewRoleHandler().Show)
	authRoute.Post("/roles", role.NewRoleHandler().Store)
	authRoute.Put("/roles/:id", role.NewRoleHandler().Update)
	authRoute.Delete("/roles/:id", role.NewRoleHandler().Delete)

	authRoute.Get("/companies/:id", company.NewCompanyHandler().Show)
	authRoute.Post("/companies", company.NewCompanyHandler().Store)
	authRoute.Put("/companies/:id", company.NewCompanyHandler().Update)
	authRoute.Delete("/companies/:id", company.NewCompanyHandler().Delete)

	// Stock Management Routes
	db := config.GetDBConnection()

	// SKU routes
	skuRepo := sku.NewSKURepository(db)
	skuService := sku.NewSKUService(skuRepo)
	skuHandler := sku.NewSKUHandler(skuService)
	authRoute.Get("/skus", skuHandler.List)
	authRoute.Get("/skus/:id", skuHandler.GetByID)
	authRoute.Post("/skus", skuHandler.Create)
	authRoute.Put("/skus/:id", skuHandler.Update)
	authRoute.Delete("/skus/:id", skuHandler.Delete)

	// Facility routes
	facilityRepo := facility.NewFacilityRepository(db)
	facilityService := facility.NewFacilityService(facilityRepo)
	facilityHandler := facility.NewFacilityHandler(facilityService)
	authRoute.Get("/facilities", facilityHandler.List)
	authRoute.Get("/facilities/:id", facilityHandler.GetByID)
	authRoute.Post("/facilities", facilityHandler.Create)
	authRoute.Put("/facilities/:id", facilityHandler.Update)
	authRoute.Delete("/facilities/:id", facilityHandler.Delete)

	// Facility SKU routes
	facilitySKURepo := facility_sku.NewFacilitySKURepository(db)
	facilitySKUService := facility_sku.NewFacilitySKUService(facilitySKURepo)
	facilitySKUHandler := facility_sku.NewFacilitySKUHandler(facilitySKUService)
	authRoute.Get("/facilities/:facility_id/skus", facilitySKUHandler.ListByFacility)
	authRoute.Post("/facilities/:facility_id/skus", facilitySKUHandler.AssignSKU)
	authRoute.Put("/facilities/:facility_id/skus/:sku_id", facilitySKUHandler.UpdateThreshold)
	authRoute.Delete("/facilities/:facility_id/skus/:sku_id", facilitySKUHandler.UnassignSKU)

	// Vehicle routes
	vehicleRepo := vehicle.NewVehicleRepository(db)
	vehicleService := vehicle.NewVehicleService(vehicleRepo)
	vehicleHandler := vehicle.NewVehicleHandler(vehicleService)
	authRoute.Get("/vehicles", vehicleHandler.ListVehicles)
	authRoute.Get("/vehicles/:id", vehicleHandler.GetVehicle)
	authRoute.Post("/vehicles", vehicleHandler.CreateVehicle)
	authRoute.Put("/vehicles/:id", vehicleHandler.UpdateVehicle)
	authRoute.Delete("/vehicles/:id", vehicleHandler.DeleteVehicle)
	authRoute.Get("/facilities/:facility_id/vehicles", vehicleHandler.ListVehiclesByFacility)

	// Stock Transaction routes
	stockRepo := stock.NewStockRepository(db)
	stockService := stock.NewStockService(stockRepo, facilitySKURepo, vehicleRepo)
	stockHandler := stock.NewStockHandler(stockService)
	authRoute.Get("/stock/transactions", stockHandler.ListTransactions)
	authRoute.Get("/stock/transactions/:id", stockHandler.GetTransactionByID)
	authRoute.Post("/stock/transactions", stockHandler.CreateTransaction)
	authRoute.Get("/stock/on-hand", stockHandler.ListOnHandStock)

	// Dashboard routes
	dashboardRepo := dashboard.NewDashboardRepository(db)
	dashboardService := dashboard.NewDashboardService(dashboardRepo)
	dashboardHandler := dashboard.NewDashboardHandler(dashboardService)
	authRoute.Get("/dashboard/overview", dashboardHandler.GetOverview)
	authRoute.Get("/dashboard/stock-movement", dashboardHandler.GetStockMovement)
	authRoute.Get("/dashboard/top-inbound", dashboardHandler.GetTopInboundProducts)
	authRoute.Get("/dashboard/top-outbound", dashboardHandler.GetTopOutboundProducts)
	authRoute.Get("/dashboard/facility-stock", dashboardHandler.GetFacilityStock)
	authRoute.Get("/dashboard/stock-distribution", dashboardHandler.GetStockDistribution)
	authRoute.Get("/dashboard/top-moving-skus", dashboardHandler.GetTopMovingSKUs)

	// Import routes
	importService := importdata.NewImportService(db)
	importHandler := importdata.NewImportHandler(importService)
	authRoute.Post("/import/sku-facility-sku", importHandler.ImportSKUAndFacilitySKU)
	authRoute.Post("/import/stock-adjustment", importHandler.ImportStockAdjustment)

	// Superadmin routes - require both AuthMiddleware and SuperadminMiddleware
	superadminRoute := authRoute.Group("/superadmin", middleware.SuperadminMiddleware)
	superadminRepo := superadmin.NewSuperadminRepository(db)
	superadminService := superadmin.NewSuperadminService(superadminRepo)
	superadminHandler := superadmin.NewSuperadminHandler(superadminService)

	// User management
	superadminRoute.Get("/users", superadminHandler.ListUsers)
	superadminRoute.Get("/users/:id", superadminHandler.GetUser)
	superadminRoute.Post("/users", superadminHandler.CreateUser)
	superadminRoute.Put("/users/:id", superadminHandler.UpdateUser)
	superadminRoute.Delete("/users/:id", superadminHandler.DeleteUser)

	// Company management
	superadminRoute.Get("/companies", superadminHandler.ListCompanies)
	superadminRoute.Get("/companies/:id", superadminHandler.GetCompany)
	superadminRoute.Post("/companies", superadminHandler.CreateCompany)
	superadminRoute.Put("/companies/:id", superadminHandler.UpdateCompany)
	superadminRoute.Delete("/companies/:id", superadminHandler.DeleteCompany)

	// User-Company assignment
	superadminRoute.Post("/assign-user", superadminHandler.AssignUserToCompany)
	superadminRoute.Get("/users/:user_id/companies", superadminHandler.GetUserCompanies)
	superadminRoute.Delete("/users/:user_id/companies/:company_id", superadminHandler.RemoveUserFromCompany)
}
