package main

import (
	"StockManagementServer/cmd"
	"StockManagementServer/internal/config"
)

// @title Stock Management API
// @version 1.0
// @description API documentation for Stock Management System with multi-tenant support
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@transtrack.co

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:4000
// @BasePath /
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @tag.name Superadmin
// @tag.description Superadmin endpoints for managing users, companies, and user-company assignments

func main() {
	config.InitEnv()
	cmd.Execute()
}
