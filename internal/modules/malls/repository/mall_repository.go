package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	"gorm.io/gorm"
)

type MallRepository interface {
	Create(ctx context.Context, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID) error
	Update(ctx context.Context, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID, replaceImages bool, replaceSocialLinks bool, upsertTranslations bool, replaceCategories bool) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*mallmodels.Mall, error)
	List(ctx context.Context, filter MallFilter) ([]mallmodels.Mall, int64, error)
	ListStores(ctx context.Context, mallID uuid.UUID) ([]storemodels.Store, error)
	GetMallMetrics(ctx context.Context, mallIDs []uuid.UUID) (map[uuid.UUID]MallMetrics, error)
	GetStoreAverageRatings(ctx context.Context, storeIDs []uuid.UUID) (map[uuid.UUID]float64, error)
}

type MallMetrics struct {
	StoresCount int
	AvgRating   float64
}

type MallFilter struct {
	Query      *string
	CategoryID *uuid.UUID
	CityID     *uuid.UUID
	ZoneID     *uuid.UUID
	Lang       string
	Sort       string
	Order      string
	Page       int
	Limit      int
}

type gormMallRepository struct {
	db *gorm.DB
}

func NewMallRepository(db *gorm.DB) MallRepository {
	return &gormMallRepository{db: db}
}

func (r *gormMallRepository) Create(ctx context.Context, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(mall).Error; err != nil {
			return err
		}

		for i := range translations {
			translations[i].MallID = mall.ID
		}
		if len(translations) > 0 {
			if err := tx.Create(&translations).Error; err != nil {
				return err
			}
		}

		for i := range images {
			images[i].MallID = mall.ID
		}
		if len(images) > 0 {
			if err := tx.Create(&images).Error; err != nil {
				return err
			}
		}

		for i := range socialLinks {
			socialLinks[i].MallID = mall.ID
		}
		if len(socialLinks) > 0 {
			if err := tx.Create(&socialLinks).Error; err != nil {
				return err
			}
		}

		if err := r.replaceCategoriesWithTx(tx, mall.ID, categoryIDs); err != nil {
			return err
		}

		return nil
	})
}

func (r *gormMallRepository) Update(ctx context.Context, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID, replaceImages bool, replaceSocialLinks bool, upsertTranslations bool, replaceCategories bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(mall).Error; err != nil {
			return err
		}

		if upsertTranslations {
			if err := tx.Where("mall_id = ?", mall.ID).Delete(&mallmodels.MallTranslation{}).Error; err != nil {
				return err
			}
			for i := range translations {
				translations[i].MallID = mall.ID
			}
			if len(translations) > 0 {
				if err := tx.Create(&translations).Error; err != nil {
					return err
				}
			}
		}

		if replaceImages {
			if err := tx.Where("mall_id = ?", mall.ID).Delete(&mallmodels.MallImage{}).Error; err != nil {
				return err
			}
			for i := range images {
				images[i].MallID = mall.ID
			}
			if len(images) > 0 {
				if err := tx.Create(&images).Error; err != nil {
					return err
				}
			}
		}

		if replaceSocialLinks {
			if err := tx.Where("mall_id = ?", mall.ID).Delete(&mallmodels.MallSocialLink{}).Error; err != nil {
				return err
			}
			for i := range socialLinks {
				socialLinks[i].MallID = mall.ID
			}
			if len(socialLinks) > 0 {
				if err := tx.Create(&socialLinks).Error; err != nil {
					return err
				}
			}
		}

		if replaceCategories {
			if err := r.replaceCategoriesWithTx(tx, mall.ID, categoryIDs); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *gormMallRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&mallmodels.Mall{}, "id = ?", id).Error
}

func (r *gormMallRepository) GetByID(ctx context.Context, id uuid.UUID) (*mallmodels.Mall, error) {
	var mall mallmodels.Mall
	err := r.db.WithContext(ctx).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Translations").
		Preload("Categories.Translations").
		Preload("SocialLinks").
		Preload("Zone").
		Preload("City.Translations").
		First(&mall, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &mall, nil
}

func (r *gormMallRepository) List(ctx context.Context, filter MallFilter) ([]mallmodels.Mall, int64, error) {
	q := r.db.WithContext(ctx).Model(&mallmodels.Mall{})

	if filter.CategoryID != nil {
		q = q.Joins("JOIN mall_categories mc_filter ON mc_filter.mall_id = malls.id").
			Where("mc_filter.category_id = ?", *filter.CategoryID).
			Distinct()
	}

	if filter.Query != nil && *filter.Query != "" {
		q = q.Joins("JOIN mall_translations mt_q ON mt_q.mall_id = malls.id AND mt_q.lang = ?", filter.Lang).
			Where("mt_q.field IN ('name','description') AND mt_q.value ILIKE ?", fmt.Sprintf("%%%s%%", *filter.Query)).
			Distinct()
	}

	if filter.CityID != nil {
		q = q.Where("malls.city_id = ?", *filter.CityID)
	}

	if filter.ZoneID != nil {
		q = q.Where("malls.zone_id = ?", *filter.ZoneID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		offset := 0
		if filter.Page > 0 {
			offset = (filter.Page - 1) * filter.Limit
		}
		q = q.Offset(offset).Limit(filter.Limit)
	}

	sortOrder := "DESC"
	if filter.Order == "asc" {
		sortOrder = "ASC"
	}

	orderClause := "malls.created_at " + sortOrder
	if filter.Sort == "name" {
		lang := "en"
		if filter.Lang == "ar" {
			lang = "ar"
		}
		orderClause = fmt.Sprintf("(SELECT value FROM mall_translations WHERE mall_id = malls.id AND field = 'name' AND lang = '%s' LIMIT 1) %s", lang, sortOrder)
	}

	var malls []mallmodels.Mall
	err := q.
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Translations").
		Preload("Categories.Translations").
		Preload("SocialLinks").
		Preload("Zone").
		Preload("City.Translations").
		Order(orderClause).
		Find(&malls).Error
	if err != nil {
		return nil, 0, err
	}
	return malls, total, nil
}

func (r *gormMallRepository) ListStores(ctx context.Context, mallID uuid.UUID) ([]storemodels.Store, error) {
	var stores []storemodels.Store
	err := r.db.WithContext(ctx).
		Where("mall_id = ?", mallID).
		Preload("Translations").
		Preload("Categories.Translations").
		Order("created_at DESC").
		Find(&stores).Error
	if err != nil {
		return nil, err
	}
	return stores, nil
}

func (r *gormMallRepository) GetMallMetrics(ctx context.Context, mallIDs []uuid.UUID) (map[uuid.UUID]MallMetrics, error) {
	metrics := make(map[uuid.UUID]MallMetrics, len(mallIDs))
	if len(mallIDs) == 0 {
		return metrics, nil
	}

	type mallMetricRow struct {
		MallID      uuid.UUID `gorm:"column:mall_id"`
		StoresCount int       `gorm:"column:stores_count"`
		AvgRating   float64   `gorm:"column:avg_rating"`
	}

	var rows []mallMetricRow
	err := r.db.WithContext(ctx).
		Table("malls").
		Select(`
			malls.id AS mall_id,
			COALESCE(store_counts.stores_count, 0) AS stores_count,
			COALESCE(mall_ratings.avg_rating, 0) AS avg_rating
		`).
		Joins(`
			LEFT JOIN (
				SELECT mall_id, COUNT(*) AS stores_count
				FROM stores
				WHERE deleted_at IS NULL
				GROUP BY mall_id
			) AS store_counts ON store_counts.mall_id = malls.id
		`).
		Joins(`
			LEFT JOIN (
				SELECT reviewable_id, AVG(rating)::float8 AS avg_rating
				FROM reviews
				WHERE reviewable_type = 'mall' AND deleted_at IS NULL
				GROUP BY reviewable_id
			) AS mall_ratings ON mall_ratings.reviewable_id = malls.id
		`).
		Where("malls.id IN ?", mallIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		metrics[row.MallID] = MallMetrics{
			StoresCount: row.StoresCount,
			AvgRating:   row.AvgRating,
		}
	}

	return metrics, nil
}

func (r *gormMallRepository) GetStoreAverageRatings(ctx context.Context, storeIDs []uuid.UUID) (map[uuid.UUID]float64, error) {
	ratings := make(map[uuid.UUID]float64, len(storeIDs))
	if len(storeIDs) == 0 {
		return ratings, nil
	}

	type storeRatingRow struct {
		StoreID   uuid.UUID `gorm:"column:store_id"`
		AvgRating float64   `gorm:"column:avg_rating"`
	}

	var rows []storeRatingRow
	err := r.db.WithContext(ctx).
		Table("reviews").
		Select("reviewable_id AS store_id, AVG(rating)::float8 AS avg_rating").
		Where("reviewable_type = ? AND reviewable_id IN ? AND deleted_at IS NULL", "store", storeIDs).
		Group("reviewable_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		ratings[row.StoreID] = row.AvgRating
	}

	return ratings, nil
}

func (r *gormMallRepository) replaceCategoriesWithTx(tx *gorm.DB, mallID uuid.UUID, categoryIDs []uuid.UUID) error {
	if err := tx.Where("mall_id = ?", mallID).Delete(&mallmodels.MallCategory{}).Error; err != nil {
		return err
	}
	if len(categoryIDs) == 0 {
		return nil
	}
	rows := make([]mallmodels.MallCategory, 0, len(categoryIDs))
	for _, categoryID := range categoryIDs {
		rows = append(rows, mallmodels.MallCategory{MallID: mallID, CategoryID: categoryID})
	}
	return tx.Create(&rows).Error
}
