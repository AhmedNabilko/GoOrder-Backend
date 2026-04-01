package handlers

import (
	"mime/multipart"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/dto"
	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/service"
)

const maxCombinedFileSize = 15 * 1024 * 1024 // 15MB

// ImportHandler handles catalog import HTTP requests.
type ImportHandler struct {
	service *service.ImportService
}

// NewImportHandler creates a new ImportHandler.
func NewImportHandler(svc *service.ImportService) *ImportHandler {
	return &ImportHandler{service: svc}
}

// Import handles POST /api/v1/admin/stores/:store_id/catalog/import
func (h *ImportHandler) Import(c *fiber.Ctx) error {
	// Parse store_id from path
	storeIDStr := c.Params("store_id")
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid store ID format", err))
	}

	// Check store exists
	exists, err := h.service.StoreExists(c.Context(), storeID)
	if err != nil {
		return responses.Error(c, errors.InternalServerError("Failed to verify store", err))
	}
	if !exists {
		return responses.Error(c, errors.NotFound("Store not found", nil))
	}

	// Get multipart form
	form, err := c.MultipartForm()
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid multipart form data", err))
	}

	// Validate all four files are present
	itemsFile := form.File["file_items"]
	groupsFile := form.File["file_groups"]
	valuesFile := form.File["file_values"]
	translationsFile := form.File["file_translations"]

	if len(itemsFile) == 0 {
		return responses.Error(c, errors.BadRequest("Missing required file: file_items", nil))
	}
	if len(groupsFile) == 0 {
		return responses.Error(c, errors.BadRequest("Missing required file: file_groups", nil))
	}
	if len(valuesFile) == 0 {
		return responses.Error(c, errors.BadRequest("Missing required file: file_values", nil))
	}
	if len(translationsFile) == 0 {
		return responses.Error(c, errors.BadRequest("Missing required file: file_translations", nil))
	}

	// Check combined file size
	var totalSize int64
	for _, files := range [][]*multipart.FileHeader{itemsFile, groupsFile, valuesFile, translationsFile} {
		for _, f := range files {
			totalSize += f.Size
		}
	}
	if totalSize > maxCombinedFileSize {
		log.Warn().
			Str("store_id", storeID.String()).
			Int64("total_bytes", totalSize).
			Int64("max_bytes", maxCombinedFileSize).
			Msg("Import rejected: payload too large")
		return responses.Error(c, errors.NewAppError(
			"PAYLOAD_TOO_LARGE",
			"Combined CSV file size exceeds 15MB limit",
			fiber.StatusRequestEntityTooLarge,
			nil,
		))
	}

	// Open file readers
	itemsReader, err := itemsFile[0].Open()
	if err != nil {
		return responses.Error(c, errors.BadRequest("Failed to open file_items", err))
	}
	defer itemsReader.Close()

	groupsReader, err := groupsFile[0].Open()
	if err != nil {
		return responses.Error(c, errors.BadRequest("Failed to open file_groups", err))
	}
	defer groupsReader.Close()

	valuesReader, err := valuesFile[0].Open()
	if err != nil {
		return responses.Error(c, errors.BadRequest("Failed to open file_values", err))
	}
	defer valuesReader.Close()

	translationsReader, err := translationsFile[0].Open()
	if err != nil {
		return responses.Error(c, errors.BadRequest("Failed to open file_translations", err))
	}
	defer translationsReader.Close()

	// Execute import
	result, validationErrors, err := h.service.ImportCatalog(
		c.Context(),
		storeID,
		itemsReader,
		groupsReader,
		valuesReader,
		translationsReader,
	)

	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Import failed", err))
	}

	if validationErrors != nil && len(*validationErrors) > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ImportErrorResponse{
			Errors: *validationErrors,
		})
	}

	return responses.Created(c, "Catalog import completed successfully", result)
}

// validateFileType checks that a file appears to be a CSV.
func validateFileType(filename string) bool {
	lower := strings.ToLower(filename)
	return strings.HasSuffix(lower, ".csv") || strings.HasSuffix(lower, ".csv\"")
}
