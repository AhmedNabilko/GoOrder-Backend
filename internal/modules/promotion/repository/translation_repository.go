package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresTranslationRepository struct {
	db *gorm.DB
}

func NewTranslationRepository(db *gorm.DB) TranslationRepository {
	return &postgresTranslationRepository{db: db}
}

func (r *postgresTranslationRepository) UpsertTranslations(ctx context.Context, rows []models.CampaignTranslation) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "campaign_id"},
			{Name: "field"},
			{Name: "lang"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
	}).Create(&rows).Error
}

func (r *postgresTranslationRepository) GetTranslations(ctx context.Context, campaignID uuid.UUID) ([]models.CampaignTranslation, error) {
	var rows []models.CampaignTranslation
	err := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Find(&rows).Error
	return rows, err
}

func (r *postgresTranslationRepository) DeleteTranslations(ctx context.Context, campaignID uuid.UUID, lang string) error {
	q := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID)
	if lang != "" {
		q = q.Where("lang = ?", lang)
	}
	return q.Delete(&models.CampaignTranslation{}).Error
}
