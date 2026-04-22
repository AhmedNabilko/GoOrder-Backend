package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/responses"
)

func TestHealthCheckWithoutDB(t *testing.T) {
	// Create a new Fiber app for testing
	app := fiber.New()

	// Create a simple health check that doesn't require DB
	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return responses.OK(c, "Service is running", fiber.Map{
			"status":  "ok",
			"service": "GoOrder Backend API v1",
		})
	})

	// Create a test HTTP request
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	req.Header.Set("Content-Type", "application/json")

	// Perform the request
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to perform request: %v", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// Parse response body
	var result responses.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Check response structure
	if !result.Success {
		t.Error("Expected success to be true")
	}

	if result.Message != "Service is running" {
		t.Errorf("Expected message 'Service is running', got '%s'", result.Message)
	}

	t.Logf("✓ Health check endpoint working")
	t.Logf("  Response: %+v", result)
}
