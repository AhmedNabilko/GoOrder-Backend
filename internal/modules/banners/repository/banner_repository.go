package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"

	bannermodels "github.com/robaa12/goorder-backend/internal/modules/banners/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ListFilter struct {
	CityID   *uuid.UUID
	StoreID  *uuid.UUID
	IsActive *bool
	Page     int
	Limit    int
	SortBy   string
	SortDir  string
}

type BannerRepository interface {
	Create(ctx context.Context, banner *bannermodels.Banner) error
	GetByID(ctx context.Context, id uuid.UUID) (*bannermodels.Banner, error)
	List(ctx context.Context, filter ListFilter) ([]bannermodels.Banner, int64, error)
	ListByCityActive(ctx context.Context, cityID uuid.UUID) ([]bannermodels.Banner, error)
	UpsertTranslations(ctx context.Context, rows []bannermodels.BannerTranslation) error
	Update(ctx context.Context, banner *bannermodels.Banner) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type GORMBannerRepository struct {
	db *gorm.DB
}

func NewBannerRepository(db *gorm.DB) BannerRepository {
	return &GORMBannerRepository{db: db}
}

func (r *GORMBannerRepository) Create(ctx context.Context, banner *bannermodels.Banner) error {
	return r.db.WithContext(ctx).Create(banner).Error
}

func (r *GORMBannerRepository) GetByID(ctx context.Context, id uuid.UUID) (*bannermodels.Banner, error) {
	var banner bannermodels.Banner
	err := r.db.WithContext(ctx).Preload("Translations").First(&banner, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return &banner, nil
}

func (r *GORMBannerRepository) List(ctx context.Context, filter ListFilter) ([]bannermodels.Banner, int64, error) {
	query := r.db.WithContext(ctx).Model(&bannermodels.Banner{})

	if filter.CityID != nil {
		query = query.Where("city_id = ?", *filter.CityID)
	}
	if filter.StoreID != nil {
		query = query.Where("store_id = ?", *filter.StoreID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Page > 0 && filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		query = query.Offset(offset).Limit(filter.Limit)
	}

	var banners []bannermodels.Banner
	// Apply sorting
	sortOrder := "display_order ASC NULLS LAST, created_at DESC"
	if filter.SortBy != "" {
		allowed := map[string]bool{"display_order": true, "created_at": true}
		if allowed[filter.SortBy] {
			dir := "ASC"
			if filter.SortDir == "desc" || filter.SortDir == "DESC" {
				dir = "DESC"
			}
			sortOrder = filter.SortBy + " " + dir
		}
	}
	err := query.Preload("Translations").Order(sortOrder).Find(&banners).Error
	if err != nil {
		return nil, 0, err
	}

	return banners, total, nil
}

func (r *GORMBannerRepository) ListByCityActive(ctx context.Context, cityID uuid.UUID) ([]bannermodels.Banner, error) {
	var banners []bannermodels.Banner
	err := r.db.WithContext(ctx).
		Preload("Translations").
		Where("city_id = ?", cityID).
		Where("is_active = ?", true).
		Order("display_order ASC NULLS LAST").
		Order("created_at DESC").
		Find(&banners).Error
	if err != nil {
		return nil, err
	}

	return banners, nil
}

func (r *GORMBannerRepository) UpsertTranslations(ctx context.Context, rows []bannermodels.BannerTranslation) error {
	if len(rows) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "banner_id"}, {Name: "field"}, {Name: "lang"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
	}).Create(&rows).Error
}

func (r *GORMBannerRepository) Update(ctx context.Context, banner *bannermodels.Banner) error {
	return r.db.WithContext(ctx).Save(banner).Error
}

func (r *GORMBannerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&bannermodels.Banner{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
