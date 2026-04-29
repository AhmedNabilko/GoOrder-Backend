package service

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	activitydto "github.com/robaa12/goorder-backend/internal/modules/activities/dto"
	activitymodels "github.com/robaa12/goorder-backend/internal/modules/activities/models"
	activityrepo "github.com/robaa12/goorder-backend/internal/modules/activities/repository"
	cityrepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	zonerepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
)

type ActivityService struct {
	repo     activityrepo.ActivityRepository
	cityRepo cityrepo.CityRepository
	zoneRepo zonerepo.ZoneRepository
}

func NewActivityService(repo activityrepo.ActivityRepository, cityRepo cityrepo.CityRepository, zoneRepo zonerepo.ZoneRepository) *ActivityService {
	return &ActivityService{repo: repo, cityRepo: cityRepo, zoneRepo: zoneRepo}
}

func (s *ActivityService) Create(ctx context.Context, lang string, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage) (*activitydto.ActivityResponse, error) {
	if err := s.validateCity(ctx, activity.CityID); err != nil {
		return nil, err
	}
	if err := s.validateZone(ctx, activity); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, activity, translations, images); err != nil {
		return nil, apperrors.InternalServerError("Failed to create activity", err)
	}

	created, err := s.repo.GetByID(ctx, activity.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load created activity", err)
	}

	return toResponse(created, lang), nil
}

func (s *ActivityService) Update(ctx context.Context, lang string, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage, replaceImages bool, upsertTranslations bool) (*activitydto.ActivityResponse, error) {
	if err := s.validateCity(ctx, activity.CityID); err != nil {
		return nil, err
	}
	if err := s.validateZone(ctx, activity); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, activity, translations, images, replaceImages, upsertTranslations); err != nil {
		return nil, apperrors.InternalServerError("Failed to update activity", err)
	}

	updated, err := s.repo.GetByID(ctx, activity.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load updated activity", err)
	}

	return toResponse(updated, lang), nil
}

func (s *ActivityService) GetByID(ctx context.Context, id uuid.UUID, lang string) (*activitydto.ActivityResponse, error) {
	activity, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Activity not found", err)
	}
	return toResponse(activity, lang), nil
}

func (s *ActivityService) AdminGetByID(ctx context.Context, id uuid.UUID) (*activitydto.AdminActivityResponse, error) {
	activity, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Activity not found", err)
	}

	return toAdminResponse(activity), nil
}

func (s *ActivityService) List(ctx context.Context, lang string, req *activitydto.ActivityListRequest) ([]activitydto.ActivityResponse, error) {
	filter := activityrepo.ActivityFilter{Lang: lang, Sort: "date", Order: "desc"}
	if req != nil {
		filter.Query = req.Query
		filter.CategoryID = req.CategoryID
		filter.CityID = req.CityID
		filter.ZoneID = req.ZoneID
		filter.IsActive = req.IsActive
		if req.Sort != "" {
			filter.Sort = req.Sort
		}
		if req.Order != "" {
			filter.Order = req.Order
		}
	}

	activities, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list activities", err)
	}

	out := make([]activitydto.ActivityResponse, 0, len(activities))
	for i := range activities {
		out = append(out, *toResponse(&activities[i], lang))
	}
	return out, nil
}

func (s *ActivityService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperrors.NotFound("Activity not found", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.InternalServerError("Failed to delete activity", err)
	}

	return nil
}

func (s *ActivityService) validateCity(ctx context.Context, cityID uuid.UUID) error {
	_, err := s.cityRepo.GetByID(ctx, cityID)
	if err != nil {
		return apperrors.BadRequest("Invalid city", nil)
	}
	return nil
}

func (s *ActivityService) validateZone(ctx context.Context, activity *activitymodels.Activity) error {
	if activity.ZoneID == nil {
		return nil
	}

	zone, err := s.zoneRepo.GetByID(ctx, *activity.ZoneID)
	if err != nil {
		return apperrors.BadRequest("Invalid zone", nil)
	}

	if zone.CityID != activity.CityID {
		return apperrors.BadRequest("Zone must belong to the selected city", nil)
	}

	return nil
}

func toResponse(activity *activitymodels.Activity, lang string) *activitydto.ActivityResponse {
	name := getTranslation(activity.Translations, "name", lang)

	resp := &activitydto.ActivityResponse{
		ID:         activity.ID,
		Name:       name,
		CategoryID: activity.CategoryID,
		ZoneID:     activity.ZoneID,
		Price:      activity.Price,
		Date:       activity.Date,
		Address:    activity.Address,
		CityID:     activity.CityID,
		MapURL:     activity.MapURL,
		IsActive:   activity.IsActive,
		Images:     make([]activitydto.ActivityImageResponse, 0, len(activity.Images)),
	}

	for _, image := range activity.Images {
		resp.Images = append(resp.Images, activitydto.ActivityImageResponse{
			ID:        image.ID,
			ImageURL:  image.ImageURL,
			IsDefault: image.IsDefault,
			SortOrder: image.SortOrder,
		})
	}

	return resp
}

func toAdminResponse(activity *activitymodels.Activity) *activitydto.AdminActivityResponse {
	resp := &activitydto.AdminActivityResponse{
		ID:           activity.ID,
		CategoryID:   activity.CategoryID,
		ZoneID:       activity.ZoneID,
		Price:        activity.Price,
		Date:         activity.Date,
		Address:      activity.Address,
		CityID:       activity.CityID,
		MapURL:       activity.MapURL,
		IsActive:     activity.IsActive,
		Images:       make([]activitydto.ActivityImageResponse, 0, len(activity.Images)),
		Translations: mapTranslations(activity.Translations),
		CreatedAt:    activity.CreatedAt,
		UpdatedAt:    activity.UpdatedAt,
	}

	for _, image := range activity.Images {
		resp.Images = append(resp.Images, activitydto.ActivityImageResponse{
			ID:        image.ID,
			ImageURL:  image.ImageURL,
			IsDefault: image.IsDefault,
			SortOrder: image.SortOrder,
		})
	}

	return resp
}

func getTranslation(translations []activitymodels.ActivityTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func mapTranslations(translations []activitymodels.ActivityTranslation) []activitydto.ActivityLangTranslation {
	byLang := make(map[string]*activitydto.ActivityLangTranslation)
	ordered := make([]string, 0)

	for _, row := range translations {
		item, exists := byLang[row.Lang]
		if !exists {
			item = &activitydto.ActivityLangTranslation{Lang: row.Lang}
			byLang[row.Lang] = item
			ordered = append(ordered, row.Lang)
		}

		if row.Field == "name" {
			item.Name = row.Value
		}
	}

	result := make([]activitydto.ActivityLangTranslation, 0, len(ordered))
	for _, lang := range ordered {
		result = append(result, *byLang[lang])
	}

	return result
}
