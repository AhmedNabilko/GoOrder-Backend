package service

import (
	"context"
	"encoding/csv"
	"io"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/categories/dto"
	"github.com/robaa12/goorder-backend/internal/modules/categories/models"
	"github.com/robaa12/goorder-backend/internal/modules/categories/repository"
	slugpkg "github.com/robaa12/goorder-backend/internal/pkg/slug"
)

// supportedLanguages defines the languages every category must be translated into.
var supportedLanguages = []string{"en", "ar"}

// ListParams carries query parameters for the List endpoint.
type ListParams struct {
	Q            string // Search term matched against name/description in all languages
	ParentID     *uuid.UUID
	PublishedAll bool // admin flag: include unpublished
	Page         int
	Limit        int
	SortBy       string // sort field: sort_order, created_at, name
	SortDir      string // sort direction: asc, desc
}

// CategoryService defines the business logic interface for categories.
type CategoryService interface {
	Create(ctx context.Context, req *dto.CreateCategoryRequest, lang string) (*dto.CategoryResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.CategoryResponse, error)
	GetBySlug(ctx context.Context, slug string, lang string) (*dto.CategoryResponse, error)
	List(ctx context.Context, params ListParams, lang string) ([]dto.CategoryResponse, int64, error)
	ListUsed(ctx context.Context, source, lang string, sortBy, sortDir string) ([]dto.CategoryResponse, error)
	ListUsedInZone(ctx context.Context, zoneID uuid.UUID, lang string, sortBy, sortDir string) ([]dto.CategoryResponse, error)
	ListTree(ctx context.Context, publishedOnly bool, lang string) ([]dto.CategoryResponse, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateCategoryRequest, lang string, images []models.CategoryImage, replaceImages bool) (*dto.CategoryResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ExportCSV(ctx context.Context, w io.Writer, publishedOnly bool) error
}

// categoryService is the concrete implementation.
type categoryService struct {
	repo repository.CategoryRepository
}

// NewCategoryService creates a new categoryService.
func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

// ─── Create ─────────────────────────────────────────────────────────────────

// Create validates and persists a new category with its translations.
func (s *categoryService) Create(ctx context.Context, req *dto.CreateCategoryRequest, lang string) (*dto.CategoryResponse, error) {
	// Validate all supported languages are present
	if err := s.validateTranslationCoverage(req.Translations); err != nil {
		return nil, err
	}

	// Validate parent_id exists (if provided)
	var parentUUID *uuid.UUID
	if req.ParentID != nil {
		pid, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return nil, apperrors.NewAppError("category.invalid_parent", "Parent category not found or invalid", http.StatusBadRequest, err)
		}
		_, err = s.repo.GetByID(ctx, pid)
		if err != nil {
			return nil, apperrors.NewAppError("category.invalid_parent", "Parent category not found or invalid", http.StatusBadRequest, err)
		}
		parentUUID = &pid
	}

	// Check name uniqueness per language
	for _, t := range req.Translations {
		exists, err := s.repo.NameExists(ctx, t.Lang, t.Name, nil)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to check name uniqueness", err)
		}
		if exists {
			return nil, apperrors.NewAppError("category.name_conflict", "A category with this name already exists", http.StatusConflict, nil)
		}
	}

	// Determine slug: use provided or auto-generate from English name
	categorySlug, err := s.resolveSlug(ctx, req)
	if err != nil {
		return nil, err
	}

	// Build model
	imageURLs := resolveCategoryImageURLs(req.ImageURL, req.ImageURLs)
	cat := &models.Category{
		ParentID:     parentUUID,
		Slug:         categorySlug,
		ImageURL:     firstImageURL(imageURLs),
		Href:         req.Href,
		Color:        req.Color,
		IsNew:        req.IsNew,
		IsComingSoon: req.IsComingSoon,
		IsPublished:  req.IsPublished,
		SortOrder:    req.SortOrder,
	}

	// Build EAV rows and images
	rows := inputToRows(uuid.Nil, req.Translations)
	images := buildCategoryImages(imageURLs)

	if err := s.repo.Create(ctx, cat, rows, images); err != nil {
		return nil, apperrors.InternalServerError("Failed to create category", err)
	}

	// Fetch fresh with translations to build response
	created, err := s.repo.GetByID(ctx, cat.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch created category", err)
	}

	return buildResponse(created, lang, 0), nil
}

// resolveSlug determines the slug for a new category.
// If req.Slug is provided, validates format and uniqueness.
// If req.Slug is nil, auto-generates from English name with collision handling.
func (s *categoryService) resolveSlug(ctx context.Context, req *dto.CreateCategoryRequest) (string, error) {
	if req.Slug != nil && *req.Slug != "" {
		// Custom slug provided - validate format
		if !slugpkg.ValidateSlug(*req.Slug) {
			return "", apperrors.NewAppError("category.slug_invalid", "Slug must be lowercase alphanumeric with hyphens, 1-255 characters, no leading/trailing hyphens", http.StatusBadRequest, nil)
		}
		// Check uniqueness
		exists, err := s.repo.SlugExists(ctx, *req.Slug, nil)
		if err != nil {
			return "", apperrors.InternalServerError("Failed to check slug uniqueness", err)
		}
		if exists {
			return "", apperrors.NewAppError("category.slug_conflict", "A category with this slug already exists", http.StatusConflict, nil)
		}
		return *req.Slug, nil
	}

	// Auto-generate from English name
	englishName := s.extractEnglishName(req.Translations)
	if englishName == "" {
		return "", apperrors.NewAppError("category.slug_empty", "Cannot generate slug: English name is required for auto-generation", http.StatusBadRequest, nil)
	}

	baseSlug := slugpkg.Generate(englishName)
	if baseSlug == "" {
		return "", apperrors.NewAppError("category.slug_empty", "Category name produces an empty slug after sanitization; please provide a manual slug", http.StatusBadRequest, nil)
	}

	// Handle collisions with random suffix
	return s.generateUniqueSlug(ctx, baseSlug)
}

// extractEnglishName returns the English translation name from the inputs.
func (s *categoryService) extractEnglishName(translations []dto.TranslationInput) string {
	for _, t := range translations {
		if t.Lang == "en" {
			return t.Name
		}
	}
	return ""
}

// generateUniqueSlug attempts to create a unique slug by appending random suffixes on collision.
// Retries up to 5 times before giving up (extremely unlikely to reach this limit).
func (s *categoryService) generateUniqueSlug(ctx context.Context, baseSlug string) (string, error) {
	candidate := baseSlug

	for i := 0; i < 5; i++ {
		exists, err := s.repo.SlugExists(ctx, candidate, nil)
		if err != nil {
			return "", apperrors.InternalServerError("Failed to check slug uniqueness", err)
		}
		if !exists {
			return candidate, nil
		}
		// Append random suffix for collision
		candidate = baseSlug + slugpkg.CollisionSuffix()
	}

	return "", apperrors.NewAppError("category.slug_collision", "Unable to generate unique slug after multiple attempts", http.StatusConflict, nil)
}

// ─── GetByID ────────────────────────────────────────────────────────────────

// GetByID fetches a single category by UUID and returns a translated response.
func (s *categoryService) GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.CategoryResponse, error) {
	cat, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NewAppError("category.not_found", "Category not found", http.StatusNotFound, err)
	}
	// Fetch store count for this category
	storeCount, err := s.repo.CountStoresInCategoryTree(ctx, id)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch store count", err)
	}

	return buildResponse(cat, lang, storeCount), nil
}

// GetByID fetches a single category by UUID and returns a translated response.
// GetBySlug fetches a single category by slug and returns a translated response.
// Excludes soft-deleted categories.
func (s *categoryService) GetBySlug(ctx context.Context, slug string, lang string) (*dto.CategoryResponse, error) {
	cat, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, apperrors.NewAppError("category.not_found", "Category not found", http.StatusNotFound, err)
	}
	// Fetch store count for this category
	storeCount, err := s.repo.CountStoresInCategoryTree(ctx, cat.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch store count", err)
	}

	return buildResponse(cat, lang, storeCount), nil
}

// ─── List ───────────────────────────────────────────────────────────────────

// List returns a paginated flat list of categories with translated fields.
func (s *categoryService) List(ctx context.Context, params ListParams, lang string) ([]dto.CategoryResponse, int64, error) {
	filter := repository.ListFilter{
		Q:             params.Q,
		ParentID:      params.ParentID,
		PublishedOnly: !params.PublishedAll,
		Page:          params.Page,
		Limit:         params.Limit,
		SortBy:        params.SortBy,
		SortDir:       params.SortDir,
	}

	cats, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list categories", err)
	}

	// Batch fetch store counts for all returned categories
	categoryIDs := make([]uuid.UUID, 0, len(cats))
	for i := range cats {
		categoryIDs = append(categoryIDs, cats[i].ID)
	}

	storeCounts, err := s.repo.CountStoresInCategoryTreeBatch(ctx, categoryIDs)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to fetch store counts", err)
	}

	resp := make([]dto.CategoryResponse, 0, len(cats))
	for i := range cats {
		count := storeCounts[cats[i].ID]
		resp = append(resp, *buildResponse(&cats[i], lang, count))
	}
	return resp, total, nil
}

// ListUsed returns categories assigned to a specific source entity type.
func (s *categoryService) ListUsed(ctx context.Context, source, lang string, sortBy, sortDir string) ([]dto.CategoryResponse, error) {
	if source != repository.CategoryUsageSourceMall && source != repository.CategoryUsageSourceActivity && source != repository.CategoryUsageSourceStore {
		return nil, apperrors.NewAppError("category.invalid_source", "source must be one of mall, activity, or store", http.StatusBadRequest, nil)
	}

	cats, err := s.repo.ListUsed(ctx, repository.UsageFilter{Source: source, SortBy: sortBy, SortDir: sortDir})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list categories", err)
	}

	categoryIDs := make([]uuid.UUID, 0, len(cats))
	for i := range cats {
		categoryIDs = append(categoryIDs, cats[i].ID)
	}

	storeCounts, err := s.repo.CountStoresInCategoryTreeBatch(ctx, categoryIDs)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch store counts", err)
	}

	resp := make([]dto.CategoryResponse, 0, len(cats))
	for i := range cats {
		count := storeCounts[cats[i].ID]
		resp = append(resp, *buildResponse(&cats[i], lang, count))
	}
	return resp, nil
}

// ListUsedInZone returns categories assigned to any mall, store, or activity in the zone.
func (s *categoryService) ListUsedInZone(ctx context.Context, zoneID uuid.UUID, lang string, sortBy, sortDir string) ([]dto.CategoryResponse, error) {
	cats, err := s.repo.ListUsed(ctx, repository.UsageFilter{ZoneID: &zoneID, SortBy: sortBy, SortDir: sortDir})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list categories", err)
	}

	categoryIDs := make([]uuid.UUID, 0, len(cats))
	for i := range cats {
		categoryIDs = append(categoryIDs, cats[i].ID)
	}

	storeCounts, err := s.repo.CountStoresInCategoryTreeBatch(ctx, categoryIDs)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch store counts", err)
	}

	resp := make([]dto.CategoryResponse, 0, len(cats))
	for i := range cats {
		count := storeCounts[cats[i].ID]
		resp = append(resp, *buildResponse(&cats[i], lang, count))
	}
	return resp, nil
}

// ─── ListTree ───────────────────────────────────────────────────────────────

// ListTree returns root categories with recursively preloaded children,
// all translated for the given lang.
func (s *categoryService) ListTree(ctx context.Context, publishedOnly bool, lang string) ([]dto.CategoryResponse, error) {
	cats, err := s.repo.ListTree(ctx, publishedOnly)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch category tree", err)
	}

	allCategoryIDs := collectAllCategoryIDsFromTree(cats)
	storeCounts, err := s.repo.CountStoresInCategoryTreeBatch(ctx, allCategoryIDs)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch store counts", err)
	}

	resp := make([]dto.CategoryResponse, 0, len(cats))
	for i := range cats {
		resp = append(resp, *buildResponseWithCounts(&cats[i], lang, storeCounts))
	}
	return resp, nil
}

// ─── Update ─────────────────────────────────────────────────────────────────

// Update applies changes to an existing category.
func (s *categoryService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateCategoryRequest, lang string, images []models.CategoryImage, replaceImages bool) (*dto.CategoryResponse, error) {
	cat, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NewAppError("category.not_found", "Category not found", http.StatusNotFound, err)
	}

	// Validate and resolve new parent_id (if provided)
	if req.ClearParentID {
		cat.ParentID = nil
	} else if req.ParentID != nil {
		pid, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return nil, apperrors.NewAppError("category.invalid_parent", "Parent category not found or invalid", http.StatusBadRequest, err)
		}
		// Ensure parent exists
		if _, err := s.repo.GetByID(ctx, pid); err != nil {
			return nil, apperrors.NewAppError("category.invalid_parent", "Parent category not found or invalid", http.StatusBadRequest, err)
		}
		// Cycle detection: new parent must not be a descendant of the current category
		isDesc, err := s.repo.IsAncestor(ctx, id, pid)
		if err != nil {
			return nil, apperrors.InternalServerError("Cycle detection failed", err)
		}
		if isDesc || pid == id {
			return nil, apperrors.NewAppError("category.circular_parent", "A category cannot be its own ancestor", http.StatusBadRequest, nil)
		}
		cat.ParentID = &pid
	}

	// Check name uniqueness for provided translations (exclude self)
	for _, t := range req.Translations {
		exists, err := s.repo.NameExists(ctx, t.Lang, t.Name, &id)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to check name uniqueness", err)
		}
		if exists {
			return nil, apperrors.NewAppError("category.name_conflict", "A category with this name already exists", http.StatusConflict, nil)
		}
	}

	imageURLs := resolveCategoryImageURLs(req.ImageURL, req.ImageURLs)

	if len(imageURLs) > 0 {
		cat.ImageURL = firstImageURL(imageURLs)
	}
	if req.Href != nil {
		cat.Href = req.Href
	}
	if req.Color != nil {
		cat.Color = req.Color
	}
	if req.IsNew != nil {
		cat.IsNew = *req.IsNew
	}
	if req.IsComingSoon != nil {
		cat.IsComingSoon = *req.IsComingSoon
	}
	if req.IsPublished != nil {
		cat.IsPublished = *req.IsPublished
	}
	if req.SortOrder != nil {
		cat.SortOrder = *req.SortOrder
	}

	if err := s.repo.Update(ctx, cat, images, replaceImages); err != nil {
		return nil, apperrors.InternalServerError("Failed to update category", err)
	}

	// Upsert provided translation rows
	if len(req.Translations) > 0 {
		rows := inputToRows(id, req.Translations)
		if err := s.repo.UpsertTranslations(ctx, rows); err != nil {
			return nil, apperrors.InternalServerError("Failed to update translations", err)
		}
	}

	// Fetch fresh record
	updated, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch updated category", err)
	}
	return buildResponse(updated, lang, 0), nil
}

// ─── Delete ─────────────────────────────────────────────────────────────────

// Delete soft-deletes a category by ID.
func (s *categoryService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.NewAppError("category.not_found", "Category not found", http.StatusNotFound, err)
	}
	return nil
}

// ExportCSV streams all categories as CSV to the provided writer.
const exportBatchSize = 500

func (s *categoryService) ExportCSV(ctx context.Context, w io.Writer, publishedOnly bool) error {
	cw := csv.NewWriter(w)

	if err := cw.Write([]string{"id", "name", "slug"}); err != nil {
		return err
	}
	cw.Flush()

	for offset := 0; ; offset += exportBatchSize {
		if ctx.Err() != nil {
			return nil
		}

		rows, err := s.repo.ExportBatch(ctx, publishedOnly, offset, exportBatchSize)
		if err != nil {
			return err
		}

		for _, row := range rows {
			if err := cw.Write([]string{row.ID.String(), row.Name, row.Slug}); err != nil {
				return err
			}
		}

		cw.Flush()

		if len(rows) < exportBatchSize {
			break
		}
	}

	return cw.Error()
}

// validateTranslationCoverage ensures every supported language has a translation entry.
func (s *categoryService) validateTranslationCoverage(inputs []dto.TranslationInput) error {
	covered := map[string]bool{}
	for _, t := range inputs {
		covered[t.Lang] = true
	}
	for _, lang := range supportedLanguages {
		if !covered[lang] {
			return apperrors.NewAppError(
				"category.missing_translations",
				"Translations for all supported languages are required",
				http.StatusBadRequest,
				nil,
			)
		}
	}
	return nil
}

// inputToRows converts TranslationInput slice to EAV CategoryTranslation rows.
// categoryID can be uuid.Nil when called before insertion; repo.Create sets the real ID.
func inputToRows(categoryID uuid.UUID, inputs []dto.TranslationInput) []models.CategoryTranslation {
	var rows []models.CategoryTranslation
	for _, t := range inputs {
		rows = append(rows, models.CategoryTranslation{
			CategoryID: categoryID,
			Field:      "name",
			Lang:       t.Lang,
			Value:      t.Name,
		})
		if t.Description != nil {
			rows = append(rows, models.CategoryTranslation{
				CategoryID: categoryID,
				Field:      "description",
				Lang:       t.Lang,
				Value:      *t.Description,
			})
		}
	}
	return rows
}

// resolveTranslation picks name and description from EAV rows for a given lang.
func resolveTranslation(rows []models.CategoryTranslation, lang string) (name string, description *string) {
	for _, r := range rows {
		if r.Lang != lang {
			continue
		}
		switch r.Field {
		case "name":
			name = r.Value
		case "description":
			v := r.Value
			description = &v
		}
	}
	return
}

func resolveCategoryImageURLs(primary *string, imageURLs []string) []string {
	resolved := make([]string, 0, len(imageURLs)+1)
	if len(imageURLs) > 0 {
		resolved = append(resolved, imageURLs...)
	} else if primary != nil && *primary != "" {
		resolved = append(resolved, *primary)
	}
	return resolved
}

func firstImageURL(imageURLs []string) *string {
	if len(imageURLs) == 0 {
		return nil
	}
	first := imageURLs[0]
	return &first
}

func buildCategoryImages(imageURLs []string) []models.CategoryImage {
	images := make([]models.CategoryImage, 0, len(imageURLs))
	for index, url := range imageURLs {
		images = append(images, models.CategoryImage{
			URL:       url,
			SortOrder: index,
		})
	}
	return images
}

// collectAllCategoryIDsFromTree recursively collects all category IDs from a tree structure.
func collectAllCategoryIDsFromTree(cats []models.Category) []uuid.UUID {
	var ids []uuid.UUID
	var collect func(cat *models.Category)
	collect = func(cat *models.Category) {
		ids = append(ids, cat.ID)
		for i := range cat.Children {
			collect(&cat.Children[i])
		}
	}
	for i := range cats {
		collect(&cats[i])
	}
	return ids
}

// buildResponse assembles a CategoryResponse from a Category model for the given lang.
func buildResponse(cat *models.Category, lang string, storeCount int) *dto.CategoryResponse {
	name, description := resolveTranslation(cat.Translations, lang)

	resp := &dto.CategoryResponse{
		ID:           cat.ID.String(),
		Slug:         cat.Slug,
		ImageURL:     cat.ImageURL,
		Href:         cat.Href,
		Color:        cat.Color,
		IsNew:        cat.IsNew,
		IsComingSoon: cat.IsComingSoon,
		IsPublished:  cat.IsPublished,
		SortOrder:    cat.SortOrder,
		Name:         name,
		Description:  description,
		CreatedAt:    cat.CreatedAt,
		UpdatedAt:    cat.UpdatedAt,
		StoreCount:   storeCount,
	}

	if len(cat.Images) > 0 {
		resp.Images = make([]dto.CategoryImageResponse, 0, len(cat.Images))
		for _, image := range cat.Images {
			resp.Images = append(resp.Images, dto.CategoryImageResponse{
				ID:        image.ID,
				URL:       image.URL,
				SortOrder: image.SortOrder,
			})
		}
		if resp.ImageURL == nil {
			first := cat.Images[0].URL
			resp.ImageURL = &first
		}
	}

	if cat.ParentID != nil {
		s := cat.ParentID.String()
		resp.ParentID = &s
	}

	return resp
}

// buildResponseWithCounts builds category responses recursively using a map of pre-fetched store counts.
func buildResponseWithCounts(cat *models.Category, lang string, storeCounts map[uuid.UUID]int) *dto.CategoryResponse {
	resp := buildResponse(cat, lang, storeCounts[cat.ID])
	for i := range cat.Children {
		resp.Children = append(resp.Children, *buildResponseWithCounts(&cat.Children[i], lang, storeCounts))
	}
	return resp
}
