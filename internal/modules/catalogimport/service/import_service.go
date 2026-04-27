package service

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/dto"
	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/repository"
	menuModels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

// StoreChecker checks if a store exists.
type StoreChecker interface {
	GetByID(ctx context.Context, id uuid.UUID) (interface{}, error)
}

// ImportService orchestrates the catalog import flow:
// parse → validate → download images → atomic transaction → build response
type ImportService struct {
	parser         *CSVParser
	validator      *Validator
	imageProxy     *ImageProxy
	repo           repository.ImportRepository
	categoryLookup CategoryLookup
	storageService storage.StorageBackend
	db             *gorm.DB
}

// NewImportService creates a new ImportService.
func NewImportService(
	repo repository.ImportRepository,
	categoryLookup CategoryLookup,
	storageBackend storage.StorageBackend,
	db *gorm.DB,
) *ImportService {
	return &ImportService{
		parser:         NewCSVParser(),
		validator:      NewValidator(categoryLookup),
		imageProxy:     NewImageProxy(storageBackend),
		repo:           repo,
		categoryLookup: categoryLookup,
		storageService: storageBackend,
		db:             db,
	}
}

// ImportCatalog performs the full catalog import flow.
func (s *ImportService) ImportCatalog(
	ctx context.Context,
	storeID uuid.UUID,
	itemsReader io.Reader,
	groupsReader io.Reader,
	valuesReader io.Reader,
	translationsReader io.Reader,
) (*dto.ImportResult, *[]dto.ValidationError, error) {
	log.Info().Str("store_id", storeID.String()).Msg("Catalog import request received")

	// 1. Check concurrent import lock
	locked, err := s.repo.TryAcquireLock(ctx, storeID)
	if err != nil {
		log.Error().Err(err).Str("store_id", storeID.String()).Msg("Failed to check import lock")
		return nil, nil, errors.InternalServerError("Failed to check import lock", err)
	}
	if !locked {
		log.Warn().Str("store_id", storeID.String()).Msg("Import rejected: concurrent import in progress")
		return nil, nil, errors.Conflict("Another import is already in progress for this store", nil)
	}

	// 2. Parse CSVs
	parseResult := s.parser.ParseAll(itemsReader, groupsReader, valuesReader, translationsReader)
	log.Debug().
		Int("items", len(parseResult.Data.Items)).
		Int("groups", len(parseResult.Data.Groups)).
		Int("values", len(parseResult.Data.Values)).
		Int("translations", len(parseResult.Data.Translations)).
		Int("structural_errors", len(parseResult.Errors)).
		Msg("CSV parsing complete")
	if len(parseResult.Errors) > 0 {
		return nil, &parseResult.Errors, nil
	}

	// 3. Relational validation
	valErrors := s.validator.Validate(ctx, parseResult.Data)
	log.Debug().Int("validation_errors", len(valErrors)).Msg("Relational validation complete")
	if len(valErrors) > 0 {
		return nil, &valErrors, nil
	}

	// 4. Resolve category slugs to UUIDs
	categoryMap, err := s.resolveCategorySlugs(ctx, parseResult.Data.Items)
	if err != nil {
		log.Error().Err(err).Str("store_id", storeID.String()).Msg("Failed to resolve category slugs")
		return nil, nil, errors.InternalServerError("Failed to resolve category slugs", err)
	}
	log.Debug().Int("resolved_categories", len(categoryMap)).Msg("Category slugs resolved")

	// 5. Download images (before transaction)
	log.Debug().Int("items_with_images", countImageURLs(parseResult.Data.Items)).Msg("Starting image download")
	imageURLs, failedImages := s.imageProxy.DownloadAndUpload(ctx, storeID, parseResult.Data.Items)
	log.Debug().
		Int("downloaded", len(imageURLs)).
		Int("failed", len(failedImages)).
		Msg("Image download complete")

	// 6. Resolve handles to UUIDs
	handleMap := s.resolveHandles(parseResult.Data)

	// 7. Check existing handles (append-only)
	existingHandles, err := s.repo.ExistingHandles(ctx, storeID)
	if err != nil {
		log.Error().Err(err).Str("store_id", storeID.String()).Msg("Failed to check existing handles")
		return nil, nil, errors.InternalServerError("Failed to check existing handles", err)
	}

	skippedHandles := s.filterSkippedHandles(parseResult.Data, existingHandles, handleMap)

	// 8. Build bulk insert data
	insertData := s.buildBulkInsertData(storeID, parseResult.Data, handleMap, imageURLs, existingHandles, categoryMap)

	// 9. Bulk insert in atomic transaction
	if err := s.repo.BulkInsert(ctx, storeID, insertData); err != nil {
		log.Error().Err(err).Str("store_id", storeID.String()).Msg("Bulk insert transaction failed")
		return nil, nil, errors.InternalServerError("Failed to import catalog", err)
	}
	log.Info().
		Str("store_id", storeID.String()).
		Int("items", len(insertData.Items)).
		Int("groups", len(insertData.Groups)).
		Int("values", len(insertData.Values)).
		Int("skipped", len(skippedHandles)).
		Msg("Catalog import transaction committed")

	// 10. Build success response
	result := s.buildResponse(insertData, skippedHandles, failedImages)

	return result, nil, nil
}

// countImageURLs returns the number of items that have a non-empty image URL.
func countImageURLs(items []dto.ItemRow) int {
	count := 0
	for _, item := range items {
		if strings.TrimSpace(item.ImageURL) != "" {
			count++
		}
	}
	return count
}

// resolveCategorySlugs collects unique category slugs from items and resolves
// each slug to its category UUID via the CategoryLookup interface.
// Returns a map of slug → category UUID.
func (s *ImportService) resolveCategorySlugs(ctx context.Context, items []dto.ItemRow) (map[string]uuid.UUID, error) {
	categoryMap := make(map[string]uuid.UUID)

	// Collect unique slugs
	slugSet := make(map[string]struct{})
	for _, item := range items {
		slug := strings.TrimSpace(item.CategorySlug)
		if slug != "" {
			slugSet[slug] = struct{}{}
		}
	}

	// Resolve each slug to a UUID
	for slug := range slugSet {
		catID, err := s.categoryLookup.GetIDBySlug(ctx, slug)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve category slug '%s': %w", slug, err)
		}
		categoryMap[slug] = catID
	}

	return categoryMap, nil
}

// resolveHandles generates UUIDs for all handles in the parsed CSV data.
// Returns a map of handle string → UUID.
func (s *ImportService) resolveHandles(data *dto.ParsedCSV) map[string]uuid.UUID {
	handleMap := make(map[string]uuid.UUID)

	for _, item := range data.Items {
		handleMap[item.Handle] = uuid.New()
	}
	for _, group := range data.Groups {
		handleMap[group.Handle] = uuid.New()
	}
	for _, val := range data.Values {
		handleMap[val.Handle] = uuid.New()
	}

	return handleMap
}

// filterSkippedHandles identifies handles that already exist in the store.
func (s *ImportService) filterSkippedHandles(
	data *dto.ParsedCSV,
	existing map[string]uuid.UUID,
	handleMap map[string]uuid.UUID,
) []string {
	var skipped []string

	for _, item := range data.Items {
		if _, exists := existing[item.Handle]; exists {
			skipped = append(skipped, item.Handle)
			delete(handleMap, item.Handle)
		}
	}
	for _, group := range data.Groups {
		if _, exists := existing[group.Handle]; exists {
			skipped = append(skipped, group.Handle)
			delete(handleMap, group.Handle)
		}
	}
	for _, val := range data.Values {
		if _, exists := existing[val.Handle]; exists {
			skipped = append(skipped, val.Handle)
			delete(handleMap, val.Handle)
		}
	}

	return skipped
}

// buildBulkInsertData converts parsed CSV data into GORM models with resolved UUIDs.
func (s *ImportService) buildBulkInsertData(
	storeID uuid.UUID,
	data *dto.ParsedCSV,
	handleMap map[string]uuid.UUID,
	imageURLs map[string]string,
	existingHandles map[string]uuid.UUID,
	categoryMap map[string]uuid.UUID,
) *repository.BulkInsertData {
	result := &repository.BulkInsertData{}

	// Build items
	for _, item := range data.Items {
		if _, skip := existingHandles[item.Handle]; skip {
			continue
		}
		itemID := handleMap[item.Handle]
		model := menuModels.MenuItem{
			BaseModel:      commonModels.BaseModel{ID: itemID},
			StoreID:        storeID,
			BasePrice:      item.PriceBase,
			CompareAtPrice: item.PriceCompareAt,
			IsActive:       item.IsActive,
			SortOrder:      item.SortOrder,
		}
		// Assign category if slug was resolved
		if catID, ok := categoryMap[item.CategorySlug]; ok {
			model.CategoryID = &catID
		}
		result.Items = append(result.Items, model)
	}

	// Build option groups
	for _, group := range data.Groups {
		if _, skip := existingHandles[group.Handle]; skip {
			continue
		}
		groupID := handleMap[group.Handle]
		itemID := handleMap[group.ItemHandle]

		isRequired := group.ModifierType == "Variant"
		model := menuModels.MenuItemOptionGroup{
			BaseModel:     commonModels.BaseModel{ID: groupID},
			MenuItemID:    itemID,
			IsRequired:    isRequired,
			MinSelections: group.MinSelect,
			MaxSelections: group.MaxSelect,
			SortOrder:     group.SortOrder,
		}
		result.Groups = append(result.Groups, model)
	}

	// Build option values
	for _, val := range data.Values {
		if _, skip := existingHandles[val.Handle]; skip {
			continue
		}
		valueID := handleMap[val.Handle]
		groupID := handleMap[val.GroupHandle]

		model := menuModels.MenuItemOptionValue{
			BaseModel:       commonModels.BaseModel{ID: valueID},
			OptionGroupID:   groupID,
			PriceAdjustment: val.PriceAdjustment,
			IsAvailable:     val.IsAvailable,
			SortOrder:       val.SortOrder,
		}
		result.Values = append(result.Values, model)
	}

	// Build translations
	for _, t := range data.Translations {
		entityID, ok := handleMap[t.Handle]
		if !ok {
			continue // Handle was skipped
		}

		// Determine entity type by checking which map has this handle
		isItem := containsHandle(data.Items, t.Handle) && !isSkipped(t.Handle, existingHandles)
		isGroup := containsGroupHandle(data.Groups, t.Handle) && !isSkipped(t.Handle, existingHandles)
		isValue := containsValueHandle(data.Values, t.Handle) && !isSkipped(t.Handle, existingHandles)

		if isItem {
			result.Translations.ItemTranslations = append(result.Translations.ItemTranslations, menuModels.MenuItemTranslation{
				MenuItemID: entityID,
				Field:      "name",
				Lang:       t.Lang,
				Value:      t.Name,
			})
			if strings.TrimSpace(t.Description) != "" {
				result.Translations.ItemTranslations = append(result.Translations.ItemTranslations, menuModels.MenuItemTranslation{
					MenuItemID: entityID,
					Field:      "description",
					Lang:       t.Lang,
					Value:      t.Description,
				})
			}
		} else if isGroup {
			result.Translations.GroupTranslations = append(result.Translations.GroupTranslations, menuModels.MenuItemOptionGroupTranslation{
				OptionGroupID: entityID,
				Field:         "name",
				Lang:          t.Lang,
				Value:         t.Name,
			})
		} else if isValue {
			result.Translations.ValueTranslations = append(result.Translations.ValueTranslations, menuModels.MenuItemOptionValueTranslation{
				OptionValueID: entityID,
				Field:         "name",
				Lang:          t.Lang,
				Value:         t.Name,
			})
		}
	}

	// Build images
	for _, item := range data.Items {
		if _, skip := existingHandles[item.Handle]; skip {
			continue
		}
		s3URL, ok := imageURLs[item.Handle]
		if !ok {
			continue
		}
		itemID := handleMap[item.Handle]
		result.Images = append(result.Images, menuModels.MenuItemImage{
			MenuItemID: itemID,
			URL:        s3URL,
			IsPrimary:  true,
			SortOrder:  0,
		})
	}

	return result
}

// buildResponse constructs the success response from insert results.
func (s *ImportService) buildResponse(
	data *repository.BulkInsertData,
	skippedHandles []string,
	failedImages []dto.FailedImage,
) *dto.ImportResult {
	result := &dto.ImportResult{
		Created: dto.CreatedSummary{
			Items:        len(data.Items),
			Groups:       len(data.Groups),
			Values:       len(data.Values),
			Translations: len(data.Translations.ItemTranslations) + len(data.Translations.GroupTranslations) + len(data.Translations.ValueTranslations),
			Images:       len(data.Images),
		},
		SkippedHandles: skippedHandles,
		FailedImages:   failedImages,
	}

	if result.SkippedHandles == nil {
		result.SkippedHandles = []string{}
	}
	if result.FailedImages == nil {
		result.FailedImages = []dto.FailedImage{}
	}

	return result
}

// Contains helpers
func containsHandle(items []dto.ItemRow, handle string) bool {
	for _, item := range items {
		if item.Handle == handle {
			return true
		}
	}
	return false
}

func containsGroupHandle(groups []dto.ModifierGroupRow, handle string) bool {
	for _, g := range groups {
		if g.Handle == handle {
			return true
		}
	}
	return false
}

func containsValueHandle(values []dto.ModifierValueRow, handle string) bool {
	for _, v := range values {
		if v.Handle == handle {
			return true
		}
	}
	return false
}

func isSkipped(handle string, existing map[string]uuid.UUID) bool {
	_, exists := existing[handle]
	return exists
}

// StoreExists checks if a store exists in the database.
func (s *ImportService) StoreExists(ctx context.Context, storeID uuid.UUID) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).
		Table("stores").
		Where("id = ? AND deleted_at IS NULL", storeID).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check store existence: %w", err)
	}
	return count > 0, nil
}
