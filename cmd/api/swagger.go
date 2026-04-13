//go:build !production
// +build !production

package main

import (
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "github.com/robaa12/goorder-backend/docs"
)

func setupSwagger(app *fiber.App) {
	// Serve Swagger UI locally
	app.Get("/swagger/*", fiberSwagger.WrapHandler)
	
	// Add redirect for bare /swagger path
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html", fiber.StatusMovedPermanently)
	})
}
