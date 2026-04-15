//go:build production
// +build production

package main

import (
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "github.com/robaa12/goorder-backend/docs"
)

func setupSwagger(app *fiber.App) {
	app.Get("/swagger/*", fiberSwagger.WrapHandler)
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html", fiber.StatusMovedPermanently)
	})
}
