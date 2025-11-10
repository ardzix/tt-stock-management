package routes

import (
	routes_api "StockManagementServer/internal/routes/v1"

	"github.com/gofiber/fiber/v2"
)

func Register(r fiber.Router) {
	api := r.Group("/api")

	routes_api.PublicRouteV1(api)
	routes_api.RouteV1(api)
}
