package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// RegisterFavoriteRoutes wires favorite endpoints.
func RegisterFavoriteRoutes(router fiber.Router, authMW fiber.Handler, handler *FavoriteHandler) {
	// All favorite routes require authentication
	favorites := router.Group("/favorites", authMW)

	// List (GET)
	favorites.Get("", handler.ListFavorites)

	// Add (POST)
	favorites.Post("", handler.AddFavorite)

	// Remove (DELETE) - must be after GET/POST to avoid route conflicts
	favorites.Delete("/:entity_type/:entity_id", handler.RemoveFavorite)
}
