package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/banners/dto"
	bannermodels "github.com/robaa12/goorder-backend/internal/modules/banners/models"
	bannerrepo "github.com/robaa12/goorder-backend/internal/modules/banners/repository"
	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	cityrepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
	"gorm.io/gorm"
)

type BannerService interface {
	Create(ctx context.Context, req *dto.CreateBannerRequest, lang string) (*dto.BannerResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.BannerResponse, error)
	List(ctx context.Context, query *dto.ListBannersQuery, lang string) ([]dto.BannerResponse, int64, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBannerRequest, lang string) (*dto.BannerResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListActiveByCity(ctx context.Context, cityID uuid.UUID, lang string) ([]dto.BannerResponse, error)
}

type CityExistenceChecker interface {
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	GetName(ctx context.Context, id uuid.UUID, lang string) (string, error)
}

type cityExistenceChecker struct {
	repo cityrepo.CityRepository
}

func NewCityExistenceChecker(repo cityrepo.CityRepository) CityExistenceChecker {
	return &cityExistenceChecker{repo: repo}
}

func (c *cityExistenceChecker) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	_, err := c.repo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (c *cityExistenceChecker) GetName(ctx context.Context, cityID uuid.UUID, lang string) (string, error) {
	city, err := c.repo.GetByID(ctx, cityID)
	if err != nil {
		return "", err
	}
	return resolveCityName(city.Translations, lang), nil
}

func resolveCityName(rows []citymodels.CityTranslation, lang string) string {
	for _, row := range rows {
		if row.Lang == lang && row.Field == "name" {
			return row.Value
		}
	}
	for _, row := range rows {
		if row.Field == "name" {
			return row.Value
		}
	}
	return ""
}

type bannerService struct {
	repo        bannerrepo.BannerRepository
	storage     storage.StorageBackend
	cityChecker CityExistenceChecker
}

func NewBannerService(repo bannerrepo.BannerRepository, storageBackend storage.StorageBackend, cityChecker CityExistenceChecker) BannerService {
	return &bannerService{
		repo:        repo,
		storage:     storageBackend,
		cityChecker: cityChecker,
	}
}

func (s *bannerService) Create(ctx context.Context, req *dto.CreateBannerRequest, lang string) (*dto.BannerResponse, error) {
	translations := normalizedTranslations(req.Translations, req.Heading, req.Description)
	if len(translations) > 0 {
		if err := s.validateTranslationCoverage(translations); err != nil {
			return nil, err
		}
	}

	headingForValidation := req.Heading
	if headingForValidation == nil {
		headingForValidation = pickHeadingForValidation(translations)
	}

	if err := s.validateCityExists(ctx, req.CityID); err != nil {
		return nil, err
	}

	if err := s.validateImageOrHeading(req.ImageURL, headingForValidation); err != nil {
		return nil, err
	}

	if err := s.validateDisplayOrder(req.DisplayOrder); err != nil {
		return nil, err
	}

	banner := &bannermodels.Banner{
		CityID:       req.CityID,
		StoreID:      req.StoreID,
		ImageURL:     req.ImageURL,
		Action:       req.Action,
		Heading:      req.Heading,
		Description:  req.Description,
		OverlayColor: req.OverlayColor,
		DisplayOrder: req.DisplayOrder,
		IsActive:     true,
	}
	if req.IsActive != nil {
		banner.IsActive = *req.IsActive
	}

	if err := s.repo.Create(ctx, banner); err != nil {
		s.rollbackUploadedImage(ctx, req.ImageURL)
		return nil, apperrors.NewAppError("banner.create_failed", "Failed to create banner", http.StatusInternalServerError, err)
	}

	translationRows := inputToRows(banner.ID, translations)
	if err := s.repo.UpsertTranslations(ctx, translationRows); err != nil {
		return nil, apperrors.NewAppError("banner.create_failed", "Failed to create banner", http.StatusInternalServerError, err)
	}
	banner.Translations = translationRows
	cityName := s.getCityName(ctx, banner.CityID, lang)

	return toBannerResponse(banner, lang, cityName), nil
}

func (s *bannerService) GetByID(ctx context.Context, id uuid.UUID, lang string) (*dto.BannerResponse, error) {
	banner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewAppError("banner.not_found", "Banner not found", http.StatusNotFound, err)
		}
		return nil, apperrors.InternalServerError("Failed to fetch banner", err)
	}

	cityName := s.getCityName(ctx, banner.CityID, lang)
	return toBannerResponse(banner, lang, cityName), nil
}

func (s *bannerService) List(ctx context.Context, query *dto.ListBannersQuery, lang string) ([]dto.BannerResponse, int64, error) {
	filter := bannerrepo.ListFilter{Page: query.Page, Limit: query.Limit, CityID: query.CityID, StoreID: query.StoreID, IsActive: query.IsActive}
	banners, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list banners", err)
	}

	results := make([]dto.BannerResponse, 0, len(banners))
	for i := range banners {
		banner := &banners[i]
		cityName := s.getCityName(ctx, banner.CityID, lang)
		results = append(results, *toBannerResponse(banner, lang, cityName))
	}

	return results, total, nil
}

func (s *bannerService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBannerRequest, lang string) (*dto.BannerResponse, error) {
	banner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewAppError("banner.not_found", "Banner not found", http.StatusNotFound, err)
		}
		return nil, apperrors.InternalServerError("Failed to fetch banner", err)
	}

	oldImageURL := valueOrEmpty(banner.ImageURL)

	if req.CityID != nil {
		if err := s.validateCityExists(ctx, *req.CityID); err != nil {
			return nil, err
		}
		banner.CityID = *req.CityID
	}

	if req.StoreIDSet {
		banner.StoreID = req.StoreID
	}

	if req.ActionSet {
		banner.Action = req.Action
	}
	if req.HeadingSet {
		banner.Heading = req.Heading
	}
	if req.DescriptionSet {
		banner.Description = req.Description
	}
	if req.OverlayColorSet {
		banner.OverlayColor = req.OverlayColor
	}
	if req.DisplayOrderSet {
		if err := s.validateDisplayOrder(req.DisplayOrder); err != nil {
			return nil, err
		}
		banner.DisplayOrder = req.DisplayOrder
	}
	if req.IsActive != nil {
		banner.IsActive = *req.IsActive
	}
	if req.ImageURLSet {
		banner.ImageURL = req.ImageURL
	}

	effectiveHeading := banner.Heading
	if effectiveHeading == nil {
		effectiveHeading = pickHeadingForValidation(req.Translations)
	}
	if err := s.validateImageOrHeading(banner.ImageURL, effectiveHeading); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, banner); err != nil {
		if req.ImageURLSet {
			s.rollbackUploadedImage(ctx, req.ImageURL)
		}
		return nil, apperrors.NewAppError("banner.update_failed", "Failed to update banner", http.StatusInternalServerError, err)
	}

	if req.TranslationsSet {
		if len(req.Translations) > 0 {
			if err := s.validateTranslationCoverage(req.Translations); err != nil {
				return nil, err
			}
		}
		if err := s.repo.UpsertTranslations(ctx, inputToRows(banner.ID, req.Translations)); err != nil {
			if req.ImageURLSet {
				s.rollbackUploadedImage(ctx, req.ImageURL)
			}
			return nil, apperrors.NewAppError("banner.update_failed", "Failed to update banner", http.StatusInternalServerError, err)
		}
	}

	if req.ImageURLSet {
		newImageURL := valueOrEmpty(banner.ImageURL)
		if oldImageURL != "" && oldImageURL != newImageURL {
			s.rollbackUploadedImage(ctx, &oldImageURL)
		}
	}

	updated, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch banner", err)
	}

	cityName := s.getCityName(ctx, updated.CityID, lang)
	return toBannerResponse(updated, lang, cityName), nil
}

func (s *bannerService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NewAppError("banner.not_found", "Banner not found", http.StatusNotFound, err)
		}
		return apperrors.InternalServerError("Failed to delete banner", err)
	}

	return nil
}

func (s *bannerService) ListActiveByCity(ctx context.Context, cityID uuid.UUID, lang string) ([]dto.BannerResponse, error) {
	if err := s.validateCityExists(ctx, cityID); err != nil {
		return nil, err
	}

	banners, err := s.repo.ListByCityActive(ctx, cityID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list city banners", err)
	}

	cityName := s.getCityName(ctx, cityID, lang)
	results := make([]dto.BannerResponse, 0, len(banners))
	for i := range banners {
		results = append(results, *toBannerResponse(&banners[i], lang, cityName))
	}

	return results, nil
}

func (s *bannerService) validateCityExists(ctx context.Context, cityID uuid.UUID) error {
	exists, err := s.cityChecker.Exists(ctx, cityID)
	if err != nil {
		return apperrors.NewAppError("banner.city_validation_failed", "Failed to validate city", http.StatusInternalServerError, err)
	}
	if !exists {
		return apperrors.NewAppError("banner.city_not_found", "City not found", http.StatusNotFound, gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *bannerService) getCityName(ctx context.Context, cityID uuid.UUID, lang string) string {
	name, err := s.cityChecker.GetName(ctx, cityID, lang)
	if err != nil {
		return ""
	}
	return name
}

func (s *bannerService) validateImageOrHeading(imageURL, heading *string) error {
	if strings.TrimSpace(valueOrEmpty(imageURL)) == "" && strings.TrimSpace(valueOrEmpty(heading)) == "" {
		return apperrors.NewAppError("banner.image_or_heading_required", "At least one of image or heading is required", http.StatusBadRequest, nil)
	}
	return nil
}

func (s *bannerService) validateDisplayOrder(displayOrder *int) error {
	if displayOrder == nil {
		return nil
	}
	if *displayOrder < 0 {
		return apperrors.NewAppError("banner.invalid_display_order", "display_order must be non-negative", http.StatusBadRequest, nil)
	}
	return nil
}

func (s *bannerService) rollbackUploadedImage(ctx context.Context, imageURL *string) {
	if s.storage == nil || imageURL == nil {
		return
	}
	key := parseStorageKey(*imageURL)
	if key == "" {
		return
	}
	_ = s.storage.DeleteFile(ctx, key)
}

func parseStorageKey(url string) string {
	trimmed := strings.TrimSpace(url)
	trimmed = strings.TrimPrefix(trimmed, "https://")
	trimmed = strings.TrimPrefix(trimmed, "http://")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) != 2 {
		return ""
	}
	key := strings.TrimSpace(parts[1])
	if idx := strings.Index(key, "?"); idx >= 0 {
		key = key[:idx]
	}
	return strings.Trim(key, "/")
}

func toBannerResponse(banner *bannermodels.Banner, lang string, cityName string) *dto.BannerResponse {
	heading, description, ctaActionText := resolveTranslation(banner.Translations, lang)
	if heading == nil {
		heading = banner.Heading
	}
	if description == nil {
		description = banner.Description
	}

	var storeIDStr *string
	if banner.StoreID != nil {
		idStr := banner.StoreID.String()
		storeIDStr = &idStr
	}

	response := &dto.BannerResponse{
		ID:            banner.ID.String(),
		CityID:        banner.CityID.String(),
		StoreID:       storeIDStr,
		CityName:      &cityName,
		ImageURL:      banner.ImageURL,
		Action:        banner.Action,
		Heading:       heading,
		Description:   description,
		CtaActionText: ctaActionText,
		Translations:  buildTranslationResponses(banner.Translations),
		OverlayColor:  banner.OverlayColor,
		DisplayOrder:  banner.DisplayOrder,
		IsActive:      banner.IsActive,
		CreatedAt:     banner.CreatedAt,
		UpdatedAt:     banner.UpdatedAt,
	}

	if banner.DeletedAt.Valid {
		deletedAt := banner.DeletedAt.Time
		response.DeletedAt = &deletedAt
	}

	return response
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func normalizedTranslations(inputs []dto.TranslationInput, heading, description *string) []dto.TranslationInput {
	if len(inputs) > 0 {
		return inputs
	}
	if heading == nil && description == nil {
		return nil
	}
	return []dto.TranslationInput{{Lang: "en", Heading: heading, Description: description}}
}

func pickHeadingForValidation(inputs []dto.TranslationInput) *string {
	for _, t := range inputs {
		if t.Lang == "en" && t.Heading != nil && strings.TrimSpace(*t.Heading) != "" {
			return t.Heading
		}
	}
	for _, t := range inputs {
		if t.Heading != nil && strings.TrimSpace(*t.Heading) != "" {
			return t.Heading
		}
	}
	return nil
}

func (s *bannerService) validateTranslationCoverage(inputs []dto.TranslationInput) error {
	for _, t := range inputs {
		if t.Lang == "en" {
			return nil
		}
	}

	return apperrors.NewAppError("banner.translation_required", "At least one English translation entry is required", http.StatusUnprocessableEntity, nil)
}

func inputToRows(bannerID uuid.UUID, inputs []dto.TranslationInput) []bannermodels.BannerTranslation {
	rows := make([]bannermodels.BannerTranslation, 0)
	for _, t := range inputs {
		if t.Heading != nil {
			rows = append(rows, bannermodels.BannerTranslation{BannerID: bannerID, Field: "heading", Lang: t.Lang, Value: *t.Heading})
		}
		if t.Description != nil {
			rows = append(rows, bannermodels.BannerTranslation{BannerID: bannerID, Field: "description", Lang: t.Lang, Value: *t.Description})
		}
		if t.CtaActionText != nil {
			rows = append(rows, bannermodels.BannerTranslation{BannerID: bannerID, Field: "cta_action_text", Lang: t.Lang, Value: *t.CtaActionText})
		}
	}
	return rows
}

func resolveTranslation(rows []bannermodels.BannerTranslation, lang string) (heading, description, ctaActionText *string) {
	var enHeading, enDescription, enCTA *string

	for i := range rows {
		row := rows[i]
		if row.Lang == lang {
			v := row.Value
			switch row.Field {
			case "heading":
				heading = &v
			case "description":
				description = &v
			case "cta_action_text":
				ctaActionText = &v
			}
		}
		if row.Lang == "en" {
			v := row.Value
			switch row.Field {
			case "heading":
				enHeading = &v
			case "description":
				enDescription = &v
			case "cta_action_text":
				enCTA = &v
			}
		}
	}

	if heading == nil {
		heading = enHeading
	}
	if description == nil {
		description = enDescription
	}
	if ctaActionText == nil {
		ctaActionText = enCTA
	}

	return heading, description, ctaActionText
}

func buildTranslationResponses(rows []bannermodels.BannerTranslation) []dto.BannerTranslationResponse {
	if len(rows) == 0 {
		return nil
	}

	byLang := make(map[string]*dto.BannerTranslationResponse)
	orderedLangs := make([]string, 0)

	for i := range rows {
		row := rows[i]
		entry, exists := byLang[row.Lang]
		if !exists {
			entry = &dto.BannerTranslationResponse{Lang: row.Lang}
			byLang[row.Lang] = entry
			orderedLangs = append(orderedLangs, row.Lang)
		}

		v := row.Value
		switch row.Field {
		case "heading":
			entry.Heading = &v
		case "description":
			entry.Description = &v
		case "cta_action_text":
			entry.CtaActionText = &v
		}
	}

	result := make([]dto.BannerTranslationResponse, 0, len(orderedLangs))
	for _, lang := range orderedLangs {
		result = append(result, *byLang[lang])
	}

	return result
}
