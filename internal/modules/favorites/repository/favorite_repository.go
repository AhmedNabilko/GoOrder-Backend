package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/favorites/models"
	"gorm.io/gorm"
)

type FavoriteRepository interface {
	Add(ctx context.Context, fav *models.Favorite) error
	Remove(ctx context.Context, userID, entityID uuid.UUID, entityType models.FavoriteType) error
	GetByUser(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.Favorite, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Favorite, error)
	Exists(ctx context.Context, userID, entityID uuid.UUID, entityType models.FavoriteType) (bool, error)
	GetFavoriteIDs(ctx context.Context, userID uuid.UUID, entityType models.FavoriteType, entityIDs []uuid.UUID) (map[uuid.UUID]bool, error)
	GetStoreInfo(ctx context.Context, storeID uuid.UUID) (string, *string, error)
	GetMallInfo(ctx context.Context, mallID uuid.UUID) (string, *string, error)
}

type ListFilter struct {
	Query      *string
	EntityType *string
	Page       int
	Limit      int
	SortBy     string
	SortDir    string
}

type Store struct {
	ID       uuid.UUID
	Name     string
	CoverURL *string
}

func (Store) TableName() string {
	return "stores"
}

type Mall struct {
	ID   uuid.UUID
	Name string
}

func (Mall) TableName() string {
	return "malls"
}

type GORMFavoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository(db *gorm.DB) FavoriteRepository {
	return &GORMFavoriteRepository{db: db}
}

func (r *GORMFavoriteRepository) Add(ctx context.Context, fav *models.Favorite) error {
	return r.db.WithContext(ctx).Create(fav).Error
}

func (r *GORMFavoriteRepository) Remove(ctx context.Context, userID, entityID uuid.UUID, entityType models.FavoriteType) error {
	result := r.db.WithContext(ctx).
		Where("user_id = ? AND entity_id = ? AND LOWER(entity_type) = LOWER(?)", userID, entityID, string(entityType)).
		Delete(&models.Favorite{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil
	}

	// Backward-compatible fallback: allow deleting by favorite row ID
	// in case clients pass favorites.id instead of entity_id.
	result = r.db.WithContext(ctx).
		Where("user_id = ? AND id = ? AND LOWER(entity_type) = LOWER(?)", userID, entityID, string(entityType)).
		Delete(&models.Favorite{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *GORMFavoriteRepository) GetByUser(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.Favorite, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Favorite{}).Where("user_id = ?", userID)

	if filter.EntityType != nil && *filter.EntityType != "" {
		q = q.Where("entity_type = ?", *filter.EntityType)
	}

	if filter.Query != nil && *filter.Query != "" {
		term := "%" + strings.ToLower(*filter.Query) + "%"
		q = q.Where("LOWER(entity_name) LIKE ?", term)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		q = q.Offset(offset).Limit(filter.Limit)
	}

	var favorites []models.Favorite

	// Apply sorting
	sortField := "created_at"
	sortDir := "DESC"
	if filter.SortBy != "" {
		allowed := map[string]bool{"created_at": true, "entity_name": true}
		if allowed[filter.SortBy] {
			sortField = filter.SortBy
			if filter.SortDir == "asc" || filter.SortDir == "ASC" {
				sortDir = "ASC"
			}
		}
	}
	if err := q.Order(sortField + " " + sortDir).Find(&favorites).Error; err != nil {
		return nil, 0, err
	}

	return favorites, total, nil
}

func (r *GORMFavoriteRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Favorite, error) {
	var fav models.Favorite
	err := r.db.WithContext(ctx).First(&fav, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &fav, nil
}

func (r *GORMFavoriteRepository) Exists(ctx context.Context, userID, entityID uuid.UUID, entityType models.FavoriteType) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Favorite{}).
		Where("user_id = ? AND entity_id = ? AND entity_type = ?", userID, entityID, entityType).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GORMFavoriteRepository) GetFavoriteIDs(ctx context.Context, userID uuid.UUID, entityType models.FavoriteType, entityIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	favorites := make(map[uuid.UUID]bool, len(entityIDs))
	if len(entityIDs) == 0 {
		return favorites, nil
	}

	type favoriteRow struct {
		EntityID uuid.UUID `gorm:"column:entity_id"`
	}

	var rows []favoriteRow
	err := r.db.WithContext(ctx).Model(&models.Favorite{}).
		Select("entity_id").
		Where("user_id = ? AND entity_type = ? AND entity_id IN ?", userID, entityType, entityIDs).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		favorites[row.EntityID] = true
	}

	return favorites, nil
}

func (r *GORMFavoriteRepository) GetStoreInfo(ctx context.Context, storeID uuid.UUID) (string, *string, error) {
	var store Store
	err := r.db.WithContext(ctx).Table("stores s").
		Select("COALESCE(st_en.value, st_ar.value, '') AS name, s.cover_url").
		Joins("LEFT JOIN store_translations st_en ON st_en.store_id = s.id AND st_en.field = ? AND st_en.lang = ? AND st_en.deleted_at IS NULL", "name", "en").
		Joins("LEFT JOIN store_translations st_ar ON st_ar.store_id = s.id AND st_ar.field = ? AND st_ar.lang = ? AND st_ar.deleted_at IS NULL", "name", "ar").
		Where("s.id = ? AND s.deleted_at IS NULL", storeID).
		First(&store).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, gorm.ErrRecordNotFound
		}
		return "", nil, err
	}
	return store.Name, store.CoverURL, nil
}

func (r *GORMFavoriteRepository) GetMallInfo(ctx context.Context, mallID uuid.UUID) (string, *string, error) {
	type result struct {
		Name  string
		Image *string
	}
	var r0 result
	err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(mt_en.value, mt_ar.value, '') AS name, (
			SELECT mi.image_url FROM mall_images mi 
			WHERE mi.mall_id = m.id AND mi.is_default = true AND mi.deleted_at IS NULL
			ORDER BY mi.sort_order ASC LIMIT 1
		) as image
		FROM malls m
		LEFT JOIN mall_translations mt_en ON mt_en.mall_id = m.id AND mt_en.field = 'name' AND mt_en.lang = 'en' AND mt_en.deleted_at IS NULL
		LEFT JOIN mall_translations mt_ar ON mt_ar.mall_id = m.id AND mt_ar.field = 'name' AND mt_ar.lang = 'ar' AND mt_ar.deleted_at IS NULL
		WHERE m.id = ? AND m.deleted_at IS NULL`, mallID).First(&r0).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, gorm.ErrRecordNotFound
		}
		return "", nil, err
	}
	return r0.Name, r0.Image, nil
}
