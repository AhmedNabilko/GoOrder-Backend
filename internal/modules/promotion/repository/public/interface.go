package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
)

// 1. Campaign Core Repository
type CampaignRepository interface {
	Create(ctx context.Context, campaign *models.Campaign, translations []models.CampaignTranslation, codes []models.CampaignCode) error

	// Minimal Fetches (Lightweight: Loads Campaign + Translations + Codes)
	// GetByIDMinimal(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) (*models.Campaign, error)
	// ListMinimal(ctx context.Context, storeID *uuid.UUID, filters map[string]interface{}, offset, limit int) ([]*models.Campaign, int64, error)

	// Full Fetches (Heavyweight: Loads Campaign + ALL relationships including Items & Admin)
	GetByID(ctx context.Context, id uuid.UUID, withItems bool, withStore bool) (*models.Campaign, error)
	List(ctx context.Context, storeID *uuid.UUID, filters dto.ListCampaignFilters, withItems bool) ([]*models.Campaign, int64, error)

	Update(ctx context.Context, campaign *models.Campaign) error
	Delete(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) error

	// Discovery Scopes
	ListByStoreIDDiscovery(ctx context.Context, storeID uuid.UUID, withItems bool, offset, limit int) ([]*models.Campaign, int64, error)
	ListByCityIDDiscovery(ctx context.Context, cityID uuid.UUID, withItems bool, offset, limit int) ([]*models.Campaign, int64, error)
}

// 2. Translation Repository
type TranslationRepository interface {
	UpsertTranslations(ctx context.Context, rows []models.CampaignTranslation) error
	GetTranslations(ctx context.Context, campaignID uuid.UUID) ([]models.CampaignTranslation, error)
	DeleteTranslations(ctx context.Context, campaignID uuid.UUID, lang string) error
}

// 3. Code Repository
type CodeRepository interface {
	AddCodes(ctx context.Context, codes []models.CampaignCode) error
	GetCampaignByCode(ctx context.Context, storeID uuid.UUID, code string) (*models.Campaign, error)
	IncrementUsageWithLock(ctx context.Context, campaignID uuid.UUID, code string) error
	UpdateCode(ctx context.Context, code *models.CampaignCode) error
	DeleteCode(ctx context.Context, codeId uuid.UUID) error
}

// 4. Item Repository
type ItemRepository interface {
	AssignItems(ctx context.Context, campaignID uuid.UUID, itemIDs []uuid.UUID) error
	GetItems(ctx context.Context, campaignID uuid.UUID) ([]models.CampaignItem, error)
	RemoveItems(ctx context.Context, campaignID uuid.UUID, itemIDs []uuid.UUID) error
	DeleteAllItems(ctx context.Context, campaignID uuid.UUID) error
	GetCampaignsByItemID(ctx context.Context, itemID uuid.UUID) ([]*models.Campaign, error)
}

// 5. Admin Repository
type AdminRepository interface {
	AssignAdmin(ctx context.Context, campaignID uuid.UUID, adminID uuid.UUID) error
	GetAdmin(ctx context.Context, campaignID uuid.UUID) (*models.CampaignAdmin, error)
	RemoveAdmin(ctx context.Context, campaignID uuid.UUID) error
}
