package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	activitymodels "github.com/robaa12/goorder-backend/internal/modules/activities/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ActivityRepository interface {
	Create(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage) error
	Update(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage, replaceImages bool, upsertTranslations bool) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error)
	List(ctx context.Context, filter ActivityFilter) ([]activitymodels.Activity, error)
}

type ActivityFilter struct {
	Query      *string
	CategoryID *uuid.UUID
	CityID     *uuid.UUID
	ZoneID     *uuid.UUID
	IsActive   *bool
	Lang       string
	Sort       string
	Order      string
}

type gormActivityRepository struct {
	db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) ActivityRepository {
	return &gormActivityRepository{db: db}
}

func (r *gormActivityRepository) Create(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(activity).Error; err != nil {
			return err
		}

		for i := range translations {
			translations[i].ActivityID = activity.ID
		}
		if len(translations) > 0 {
			if err := tx.Create(&translations).Error; err != nil {
				return err
			}
		}

		for i := range images {
			images[i].ActivityID = activity.ID
		}
		if len(images) > 0 {
			if err := tx.Create(&images).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *gormActivityRepository) Update(ctx context.Context, activity *activitymodels.Activity, translations []activitymodels.ActivityTranslation, images []activitymodels.ActivityImage, replaceImages bool, upsertTranslations bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(activity).Error; err != nil {
			return err
		}

		if upsertTranslations {
			for i := range translations {
				translations[i].ActivityID = activity.ID
			}
			if len(translations) > 0 {
				if err := tx.Clauses(clause.OnConflict{
					Columns: []clause.Column{{Name: "activity_id"}, {Name: "field"}, {Name: "lang"}},
					DoUpdates: clause.Assignments(map[string]interface{}{
						"value":      gorm.Expr("EXCLUDED.value"),
						"updated_at": gorm.Expr("CURRENT_TIMESTAMP"),
						"deleted_at": nil,
					}),
				}).Create(&translations).Error; err != nil {
					return err
				}
			}
		}

		if replaceImages {
			if err := tx.Where("activity_id = ?", activity.ID).Delete(&activitymodels.ActivityImage{}).Error; err != nil {
				return err
			}
			for i := range images {
				images[i].ActivityID = activity.ID
			}
			if len(images) > 0 {
				if err := tx.Create(&images).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (r *gormActivityRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&activitymodels.Activity{}, "id = ?", id).Error
}

func (r *gormActivityRepository) GetByID(ctx context.Context, id uuid.UUID) (*activitymodels.Activity, error) {
	var activity activitymodels.Activity
	err := r.db.WithContext(ctx).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Translations").
		First(&activity, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &activity, nil
}

func (r *gormActivityRepository) List(ctx context.Context, filter ActivityFilter) ([]activitymodels.Activity, error) {
	q := r.db.WithContext(ctx).Model(&activitymodels.Activity{})

	if filter.CategoryID != nil && *filter.CategoryID != uuid.Nil {
		q = q.Where("activities.category_id = ?", *filter.CategoryID)
	}

	if filter.CityID != nil {
		q = q.Where("activities.city_id = ?", *filter.CityID)
	}

	if filter.ZoneID != nil {
		q = q.Where("activities.zone_id = ?", *filter.ZoneID)
	}

	if filter.IsActive != nil {
		q = q.Where("activities.is_active = ?", *filter.IsActive)
	}

	if filter.Query != nil && *filter.Query != "" {
		q = q.Joins("JOIN activity_translations at_q ON at_q.activity_id = activities.id AND at_q.lang = ?", filter.Lang).
			Where("at_q.field = 'name' AND at_q.value ILIKE ?", fmt.Sprintf("%%%s%%", *filter.Query)).
			Distinct()
	}

	sortOrder := "DESC"
	if filter.Order == "asc" {
		sortOrder = "ASC"
	}

	orderClause := "activities.date " + sortOrder
	if filter.Sort == "created_at" {
		orderClause = "activities.created_at " + sortOrder
	}
	if filter.Sort == "name" {
		lang := "en"
		if filter.Lang == "ar" {
			lang = "ar"
		}
		orderClause = fmt.Sprintf("(SELECT value FROM activity_translations WHERE activity_id = activities.id AND field = 'name' AND lang = '%s' LIMIT 1) %s", lang, sortOrder)
	}

	var activities []activitymodels.Activity
	err := q.
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Translations").
		Order(orderClause).
		Find(&activities).Error
	if err != nil {
		return nil, err
	}
	return activities, nil
}
