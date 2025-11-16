package routes_api

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/pkg/helper"

	"github.com/gofiber/fiber/v2"
)

func PublicRouteV1(r fiber.Router) {
	routeV1 := r.Group("/v1/public")

	routeV1.Get("/encryption", func(ctx *fiber.Ctx) error {
		payload := ctx.Query("payload")
		cfg := config.GetEncryption()
		encrypted, err := helper.EncryptAES(payload, cfg.EncryptionKey)
		if err != nil {
			ctx.SendString(err.Error())
		}

		return ctx.SendString(encrypted)
	})

}
