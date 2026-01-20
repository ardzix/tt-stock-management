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

	// User Company routes (multi-company management) - no role check needed
	userCompanyHandler := user_company.NewUserCompanyHandler()
	authRoute.Get("/user/companies", userCompanyHandler.GetMyCompanies)
	authRoute.Post("/user/companies/switch", userCompanyHandler.SwitchCompany)

	// Company Invitation routes
	invitationHandler := company_invitation.NewCompanyInvitationHandler()
	// GET endpoints - accessible by all authenticated users (no role check)
	authRoute.Get("/invitations", invitationHandler.GetCompanyInvitations)
	authRoute.Get("/invitations/my", invitationHandler.GetMyInvitations)
	// POST endpoints - require role check (Admin only, Management blocked by middleware)
	authRoute.Post("/invitations/accept", invitationHandler.AcceptInvitation)

	// Get DB connection for repositories
	db := config.GetDBConnection()
	// Shared repos/services
	facilitySKURepo := facility_sku.NewFacilitySKURepository(db)
	vehicleRepo := vehicle.NewVehicleRepository(db)
	stockRepo := stock.NewStockRepository(db)
	stockService := stock.NewStockService(stockRepo, facilitySKURepo, vehicleRepo)
	stockHandler := stock.NewStockHandler(stockService)

	// Superadmin routes - require both AuthMiddleware and SuperadminMiddleware
	// IMPORTANT: Register superadmin routes BEFORE company routes to avoid route conflicts
	superadminRoute := authRoute.Group("/superadmin", middleware.SuperadminMiddleware)
	superadminRepo := superadmin.NewSuperadminRepository(db)
	superadminService := superadmin.NewSuperadminService(superadminRepo)
	superadminHandler := superadmin.NewSuperadminHandler(superadminService, stockService)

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

	// Dashboard
	superadminRoute.Get("/dashboard", superadminHandler.GetDashboard)

	// Data overview (superadmin read-only)
	superadminRoute.Get("/facilities/:id", superadminHandler.GetFacility)
	superadminRoute.Get("/facilities", superadminHandler.ListFacilities)
	superadminRoute.Get("/facility-skus", superadminHandler.ListFacilitySKUs)
	superadminRoute.Get("/transactions/:id", superadminHandler.GetTransactionByID)
	superadminRoute.Get("/transactions", superadminHandler.ListTransactions)
	superadminRoute.Get("/stock-on-hand", superadminHandler.ListStockOnHand)
	superadminRoute.Get("/stock-on-hand/download", superadminHandler.DownloadStockOnHand)
	superadminRoute.Get("/stock/adjustments", superadminHandler.ListStockAdjustments)

	// Company routes - require CompanyRoleMiddleware
	companyRoute := authRoute.Group("", middleware.CompanyRoleMiddleware)
	
	// Invitation POST endpoints - only Admin can create/cancel (Management blocked by middleware)
	companyRoute.Post("/invitations", invitationHandler.CreateInvitation)
	companyRoute.Post("/invitations/:id/cancel", invitationHandler.CancelInvitation)

	companyRoute.Get("/users", user.NewUserHandler().Index)
	companyRoute.Get("/users/:id", user.NewUserHandler().Show)
	companyRoute.Post("/users", user.NewUserHandler().Store)
	companyRoute.Put("/users/:id", user.NewUserHandler().Update)
	companyRoute.Delete("/users/:id", user.NewUserHandler().Delete)

	companyRoute.Get("/permissions", permission.NewPermissionHandler().Index)
	companyRoute.Post("/permissions", permission.NewPermissionHandler().Store)

	// Roles endpoint - read-only for reference (no create/update/delete)
	routeV1.Get("/roles/:id", role.NewRoleHandler().Show)

	companyRoute.Get("/companies/:id", company.NewCompanyHandler().Show)
	companyRoute.Post("/companies", company.NewCompanyHandler().Store)
	companyRoute.Put("/companies/:id", company.NewCompanyHandler().Update)
	companyRoute.Delete("/companies/:id", company.NewCompanyHandler().Delete)

	// Stock Management Routes - require CompanyRoleMiddleware
	// SKU routes
	skuRepo := sku.NewSKURepository(db)
	skuService := sku.NewSKUService(skuRepo)
	skuHandler := sku.NewSKUHandler(skuService)
	companyRoute.Get("/skus", skuHandler.List)
	companyRoute.Get("/skus/:id", skuHandler.GetByID)
	companyRoute.Post("/skus", skuHandler.Create)
	companyRoute.Put("/skus/:id", skuHandler.Update)
	companyRoute.Delete("/skus/:id", skuHandler.Delete)

	// Facility routes
	facilityRepo := facility.NewFacilityRepository(db)
	facilityService := facility.NewFacilityService(facilityRepo)
	facilityHandler := facility.NewFacilityHandler(facilityService)
	companyRoute.Get("/facilities", facilityHandler.List)
	companyRoute.Get("/facilities/:id", facilityHandler.GetByID)
	companyRoute.Post("/facilities", facilityHandler.Create)
	companyRoute.Put("/facilities/:id", facilityHandler.Update)
	companyRoute.Delete("/facilities/:id", facilityHandler.Delete)

	// Facility SKU routes
	facilitySKUService := facility_sku.NewFacilitySKUService(facilitySKURepo)
	facilitySKUHandler := facility_sku.NewFacilitySKUHandler(facilitySKUService)
	companyRoute.Get("/facilities/:facility_id/skus", facilitySKUHandler.ListByFacility)
	companyRoute.Post("/facilities/:facility_id/skus", facilitySKUHandler.AssignSKU)
	companyRoute.Put("/facilities/:facility_id/skus/:sku_id", facilitySKUHandler.UpdateThreshold)
	companyRoute.Delete("/facilities/:facility_id/skus/:sku_id", facilitySKUHandler.UnassignSKU)

	// Vehicle routes
	vehicleService := vehicle.NewVehicleService(vehicleRepo)
	vehicleHandler := vehicle.NewVehicleHandler(vehicleService)
	companyRoute.Get("/vehicles", vehicleHandler.ListVehicles)
	companyRoute.Get("/vehicles/:id", vehicleHandler.GetVehicle)
	companyRoute.Post("/vehicles", vehicleHandler.CreateVehicle)
	companyRoute.Put("/vehicles/:id", vehicleHandler.UpdateVehicle)
	companyRoute.Delete("/vehicles/:id", vehicleHandler.DeleteVehicle)
	companyRoute.Get("/facilities/:facility_id/vehicles", vehicleHandler.ListVehiclesByFacility)

	// Stock Transaction routes
	companyRoute.Get("/stock/transactions", stockHandler.ListTransactions)
	companyRoute.Get("/stock/transactions/:id", stockHandler.GetTransactionByID)
	companyRoute.Post("/stock/transactions", stockHandler.CreateTransaction)
	companyRoute.Post("/stock/transactions/:id/attachments", stockHandler.UploadAttachments)
	companyRoute.Get("/stock/transactions/:id/attachments", stockHandler.ListAttachments)
	companyRoute.Get("/stock/attachments/:attachment_id", stockHandler.GetAttachmentURL)
	companyRoute.Get("/stock/on-hand", stockHandler.ListOnHandStock)
	companyRoute.Get("/stock/on-hand/download", stockHandler.DownloadOnHandStock)
	companyRoute.Get("/stock/adjustments", stockHandler.ListAdjustments)

	// Dashboard routes
	dashboardRepo := dashboard.NewDashboardRepository(db)
	dashboardService := dashboard.NewDashboardService(dashboardRepo)
	dashboardHandler := dashboard.NewDashboardHandler(dashboardService)
	companyRoute.Get("/dashboard/overview", dashboardHandler.GetOverview)
	companyRoute.Get("/dashboard/stock-movement", dashboardHandler.GetStockMovement)
	companyRoute.Get("/dashboard/top-inbound", dashboardHandler.GetTopInboundProducts)
	companyRoute.Get("/dashboard/top-outbound", dashboardHandler.GetTopOutboundProducts)
	companyRoute.Get("/dashboard/facility-stock", dashboardHandler.GetFacilityStock)
	companyRoute.Get("/dashboard/stock-distribution", dashboardHandler.GetStockDistribution)
	companyRoute.Get("/dashboard/top-moving-skus", dashboardHandler.GetTopMovingSKUs)

	// Import routes
	importService := importdata.NewImportService(db)
	importHandler := importdata.NewImportHandler(importService)
	companyRoute.Post("/import/sku-facility-sku", importHandler.ImportSKUAndFacilitySKU)
	companyRoute.Post("/import/stock-adjustment", importHandler.ImportStockAdjustment)
}
