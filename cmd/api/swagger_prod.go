//go:build production
// +build production

package main

import "github.com/gofiber/fiber/v2"

func setupSwagger(app *fiber.App) {
	// Do nothing in production, Swagger is disabled
}
