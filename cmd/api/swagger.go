//go:build !production
// +build !production

package main

import (
	"net/url"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "github.com/robaa12/goorder-backend/docs"
	docs "github.com/robaa12/goorder-backend/docs"
)

func setupSwagger(app *fiber.App) {
	configureSwaggerInfo()

	// Serve Swagger UI locally
	app.Get("/swagger/*", fiberSwagger.FiberWrapHandler(
		fiberSwagger.URL("doc.json"),
	))

	// Add redirect for bare /swagger path
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html", fiber.StatusMovedPermanently)
	})

	// Add redirect for /swagger/ to avoid 404 on some proxies
	app.Get("/swagger/", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html", fiber.StatusMovedPermanently)
	})
}

func configureSwaggerInfo() {
	backendURL := strings.TrimSpace(os.Getenv("BACKEND_URL"))
	if backendURL == "" {
		return
	}

	u, err := url.Parse(backendURL)
	if err != nil || u.Host == "" {
		return
	}

	docs.SwaggerInfo.Host = u.Host
	if u.Path != "" && u.Path != "/" {
		docs.SwaggerInfo.BasePath = strings.TrimRight(u.Path, "/")
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme == "http" || scheme == "https" {
		docs.SwaggerInfo.Schemes = []string{scheme}
	}
}
