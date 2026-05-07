package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/robaa12/goorder-backend/internal/modules/menu/models"
)

type ListFilter struct {
	StoreID     uuid.UUID
	CategoryID  *uuid.UUID
	IsAvailable *bool
	IsActive    *bool
	Search      string
	MinPrice    *float64
	MaxPrice    *float64
	SortBy      string // "price" | "sort_order" | "created_at"
	SortDir     string // "asc" | "desc"
	Page        int
	Limit       int
}

type AdminListFilter struct {
	StoreID        uuid.UUID
	CategoryID     *uuid.UUID
	IsAvailable    *bool
	IsActive       *bool
	Search         string
	MinPrice       *float64
	MaxPrice       *float64
	SortBy         string
	SortDir        string
	Page           int
	Limit          int
	IncludeDeleted bool
}

type SortOrderItem struct {
	ID        uuid.UUID
	SortOrder int
}

type MenuRepository interface {
	Create(ctx context.Context, item *models.MenuItem, translations []models.MenuItemTranslation, images []models.MenuItemImage, groups []models.MenuItemOptionGroup) error
	GetByID(ctx context.Context, id, storeID uuid.UUID) (*models.MenuItem, error)
	GetByIDsWithDetails(ctx context.Context, ids []uuid.UUID) ([]models.MenuItem, error)
	UpsertItemTranslations(ctx context.Context, rows []models.MenuItemTranslation) error
	Delete(ctx context.Context, id, storeID uuid.UUID) error
	List(ctx context.Context, filter ListFilter) ([]models.MenuItem, int64, error)
	ListWithDetails(ctx context.Context, filter ListFilter) ([]models.MenuItem, int64, error)
	BulkToggle(ctx context.Context, storeID uuid.UUID, ids []uuid.UUID, isAvailable *bool, isActive *bool) (int64, error)
	BulkUpdateSortOrder(ctx context.Context, storeID uuid.UUID, items []SortOrderItem) (int64, error)
	Update(ctx context.Context, id, storeID uuid.UUID, item *models.MenuItem, translations []models.MenuItemTranslation, images []models.MenuItemImage, groups []models.MenuItemOptionGroup) error
	ListAdmin(ctx context.Context, storeID uuid.UUID, filter AdminListFilter) ([]models.MenuItem, int64, error)
	HardDelete(ctx context.Context, id uuid.UUID) error
}

type gormMenuRepository struct {
	db *gorm.DB
}

func NewGORMMenuRepository(db *gorm.DB) MenuRepository {
	return &gormMenuRepository{db: db}
}

func (r *gormMenuRepository) UpsertItemTranslations(ctx context.Context, rows []models.MenuItemTranslation) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "menu_item_id"}, {Name: "field"}, {Name: "lang"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
	}).Create(&rows).Error
}

func (r *gormMenuRepository) Create(ctx context.Context, item *models.MenuItem, translations []models.MenuItemTranslation, images []models.MenuItemImage, groups []models.MenuItemOptionGroup) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}

		for i := range translations {
			translations[i].MenuItemID = item.ID
		}
		if len(translations) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "menu_item_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&translations).Error; err != nil {
				return err
			}
		}

		for i := range images {
			images[i].MenuItemID = item.ID
		}
		if len(images) > 0 {
			if err := tx.Create(&images).Error; err != nil {
				return err
			}
		}

		for i := range groups {
			groups[i].MenuItemID = item.ID
			// Create group without associations (we'll create them manually below)
			if err := tx.Omit("Translations", "Values").Create(&groups[i]).Error; err != nil {
				return err
			}

			// Insert group translations
			for j := range groups[i].Translations {
				groups[i].Translations[j].OptionGroupID = groups[i].ID
			}
			if len(groups[i].Translations) > 0 {
				if err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "option_group_id"}, {Name: "field"}, {Name: "lang"}},
					DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
				}).Create(&groups[i].Translations).Error; err != nil {
					return err
				}
			}

			// Insert values
			if len(groups[i].Values) > 0 {
				for j := range groups[i].Values {
					groups[i].Values[j].OptionGroupID = groups[i].ID
				}
				if err := tx.Create(&groups[i].Values).Error; err != nil {
					return err
				}

				// Insert value translations for each value
				for j := range groups[i].Values {
					for k := range groups[i].Values[j].Translations {
						groups[i].Values[j].Translations[k].OptionValueID = groups[i].Values[j].ID
					}
					if len(groups[i].Values[j].Translations) > 0 {
						if err := tx.Clauses(clause.OnConflict{
							Columns:   []clause.Column{{Name: "option_value_id"}, {Name: "field"}, {Name: "lang"}},
							DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
						}).Create(&groups[i].Values[j].Translations).Error; err != nil {
							return err
						}
					}
				}
			}
		}

		return nil
	})
}

func (r *gormMenuRepository) GetByID(ctx context.Context, id, storeID uuid.UUID) (*models.MenuItem, error) {
	var item models.MenuItem
	err := r.db.WithContext(ctx).
		Where("id = ? AND store_id = ? AND deleted_at IS NULL", id, storeID).
		Preload("Translations").
		Preload("Images").
		Preload("OptionGroups", "deleted_at IS NULL", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Preload("OptionGroups.Translations").
		Preload("OptionGroups.Values", "deleted_at IS NULL", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Preload("OptionGroups.Values.Translations").
		First(&item).Error

	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *gormMenuRepository) GetByIDsWithDetails(ctx context.Context, ids []uuid.UUID) ([]models.MenuItem, error) {
	if len(ids) == 0 {
		return []models.MenuItem{}, nil
	}

	var items []models.MenuItem
	err := r.db.WithContext(ctx).
		Where("id IN ? AND deleted_at IS NULL", ids).
		Preload("Translations").
		Preload("Images").
		Preload("OptionGroups", "deleted_at IS NULL", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Preload("OptionGroups.Translations").
		Preload("OptionGroups.Values", "deleted_at IS NULL", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Preload("OptionGroups.Values.Translations").
		Find(&items).Error
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (r *gormMenuRepository) Delete(ctx context.Context, id, storeID uuid.UUID) error {
	var item models.MenuItem
	if err := r.db.WithContext(ctx).Where("id = ? AND store_id = ? AND deleted_at IS NULL", id, storeID).First(&item).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Delete(&item).Error
}

func buildOrderClause(sortBy, sortDir string) string {
	col := "sort_order"
	switch sortBy {
	case "price":
		col = "base_price"
	case "created_at":
		col = "created_at"
	}
	dir := "ASC"
	if sortDir == "desc" {
		dir = "DESC"
	}
	return col + " " + dir
}

func (r *gormMenuRepository) List(ctx context.Context, filter ListFilter) ([]models.MenuItem, int64, error) {
	var items []models.MenuItem
	var total int64

	query := r.db.WithContext(ctx).Model(&models.MenuItem{}).
		Where("store_id = ? AND deleted_at IS NULL", filter.StoreID)

	if filter.CategoryID != nil {
		query = query.Where(`category_id IN (
			WITH RECURSIVE cat_tree AS (
				SELECT id FROM categories WHERE id = ?
				UNION ALL
				SELECT c.id FROM categories c
				INNER JOIN cat_tree ct ON c.parent_id = ct.id
			) SELECT id FROM cat_tree
		)`, *filter.CategoryID)
	}
	if filter.IsAvailable != nil {
		query = query.Where("is_available = ?", *filter.IsAvailable)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"id IN (SELECT menu_item_id FROM menu_item_translations WHERE (field = 'name' OR field = 'description') AND value ILIKE ?)",
			search,
		)
	}
	if filter.MinPrice != nil {
		query = query.Where("base_price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("base_price <= ?", *filter.MaxPrice)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Preload("Translations").
		Preload("Images").
		Order(buildOrderClause(filter.SortBy, filter.SortDir)).
		Offset(offset).Limit(filter.Limit).
		Find(&items).Error

	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormMenuRepository) ListWithDetails(ctx context.Context, filter ListFilter) ([]models.MenuItem, int64, error) {
	var items []models.MenuItem
	var total int64

	query := r.db.WithContext(ctx).Model(&models.MenuItem{}).
		Where("store_id = ? AND deleted_at IS NULL", filter.StoreID)

	if filter.CategoryID != nil {
		query = query.Where(`category_id IN (
			WITH RECURSIVE cat_tree AS (
				SELECT id FROM categories WHERE id = ?
				UNION ALL
				SELECT c.id FROM categories c
				INNER JOIN cat_tree ct ON c.parent_id = ct.id
			) SELECT id FROM cat_tree
		)`, *filter.CategoryID)
	}
	if filter.IsAvailable != nil {
		query = query.Where("is_available = ?", *filter.IsAvailable)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"id IN (SELECT menu_item_id FROM menu_item_translations WHERE (field = 'name' OR field = 'description') AND value ILIKE ?)",
			search,
		)
	}
	if filter.MinPrice != nil {
		query = query.Where("base_price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("base_price <= ?", *filter.MaxPrice)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Preload("Translations").
		Preload("Images").
		Preload("OptionGroups", "deleted_at IS NULL", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Preload("OptionGroups.Translations").
		Preload("OptionGroups.Values", "deleted_at IS NULL", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Preload("OptionGroups.Values.Translations").
		Order(buildOrderClause(filter.SortBy, filter.SortDir)).
		Offset(offset).Limit(filter.Limit).
		Find(&items).Error

	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormMenuRepository) BulkToggle(ctx context.Context, storeID uuid.UUID, ids []uuid.UUID, isAvailable *bool, isActive *bool) (int64, error) {
	result := r.db.WithContext(ctx).Exec(`
		UPDATE menu_items 
		SET is_available = COALESCE(?, is_available), 
		    is_active = COALESCE(?, is_active), 
		    updated_at = NOW() 
		WHERE id IN ? AND store_id = ? AND deleted_at IS NULL
	`, isAvailable, isActive, ids, storeID)
	return result.RowsAffected, result.Error
}

func (r *gormMenuRepository) Update(ctx context.Context, id, storeID uuid.UUID, item *models.MenuItem, translations []models.MenuItemTranslation, images []models.MenuItemImage, groups []models.MenuItemOptionGroup) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing models.MenuItem
		if err := tx.Where("id = ? AND store_id = ? AND deleted_at IS NULL", id, storeID).First(&existing).Error; err != nil {
			return err
		}

		if err := tx.Save(item).Error; err != nil {
			return err
		}

		for i := range translations {
			translations[i].MenuItemID = id
		}
		if len(translations) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "menu_item_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&translations).Error; err != nil {
				return err
			}
		}

		if images != nil {
			if err := tx.Exec("UPDATE menu_item_images SET deleted_at = NOW() WHERE menu_item_id = ? AND deleted_at IS NULL", id).Error; err != nil {
				return err
			}
			for i := range images {
				images[i].MenuItemID = id
			}
			if len(images) > 0 {
				if err := tx.Create(&images).Error; err != nil {
					return err
				}
			}
		}

		if groups != nil {
			var existingGroups []models.MenuItemOptionGroup
			if err := tx.Where("menu_item_id = ? AND deleted_at IS NULL", id).Find(&existingGroups).Error; err != nil {
				return err
			}

			submittedGroupIDs := make(map[uuid.UUID]bool)
			for i := range groups {
				g := &groups[i]
				g.MenuItemID = id

				if g.ID != uuid.Nil {
					submittedGroupIDs[g.ID] = true
					if err := tx.Omit(clause.Associations).Save(g).Error; err != nil {
						return err
					}
				} else {
					g.ID = uuid.New()
					if err := tx.Omit(clause.Associations).Create(g).Error; err != nil {
						return err
					}
				}

				for j := range g.Translations {
					g.Translations[j].OptionGroupID = g.ID
				}
				if len(g.Translations) > 0 {
					if err := tx.Clauses(clause.OnConflict{
						Columns:   []clause.Column{{Name: "option_group_id"}, {Name: "field"}, {Name: "lang"}},
						DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
					}).Create(&g.Translations).Error; err != nil {
						return err
					}
				}

				var existingVals []models.MenuItemOptionValue
				if err := tx.Where("option_group_id = ? AND deleted_at IS NULL", g.ID).Find(&existingVals).Error; err != nil {
					return err
				}

				submittedValIDs := make(map[uuid.UUID]bool)
				for k := range g.Values {
					v := &g.Values[k]
					v.OptionGroupID = g.ID

					if v.ID != uuid.Nil {
						submittedValIDs[v.ID] = true
						if err := tx.Omit(clause.Associations).Save(v).Error; err != nil {
							return err
						}
					} else {
						v.ID = uuid.New()
						if err := tx.Omit(clause.Associations).Create(v).Error; err != nil {
							return err
						}
					}

					for t := range v.Translations {
						v.Translations[t].OptionValueID = v.ID
					}
					if len(v.Translations) > 0 {
						if err := tx.Clauses(clause.OnConflict{
							Columns:   []clause.Column{{Name: "option_value_id"}, {Name: "field"}, {Name: "lang"}},
							DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
						}).Create(&v.Translations).Error; err != nil {
							return err
						}
					}
				}

				for _, ev := range existingVals {
					if !submittedValIDs[ev.ID] {
						if err := tx.Delete(&ev).Error; err != nil {
							return err
						}
					}
				}
			}

			for _, eg := range existingGroups {
				if !submittedGroupIDs[eg.ID] {
					if err := tx.Delete(&eg).Error; err != nil {
						return err
					}
				}
			}
		}

		return nil
	})
}

func (r *gormMenuRepository) ListAdmin(ctx context.Context, storeID uuid.UUID, filter AdminListFilter) ([]models.MenuItem, int64, error) {
	var items []models.MenuItem
	var total int64

	query := r.db.WithContext(ctx).Model(&models.MenuItem{}).Where("store_id = ?", storeID)

	if filter.IncludeDeleted {
		query = query.Unscoped()
	} else {
		query = query.Where("deleted_at IS NULL")
	}

	if filter.CategoryID != nil {
		query = query.Where(`category_id IN (
			WITH RECURSIVE cat_tree AS (
				SELECT id FROM categories WHERE id = ?
				UNION ALL
				SELECT c.id FROM categories c
				INNER JOIN cat_tree ct ON c.parent_id = ct.id
			) SELECT id FROM cat_tree
		)`, *filter.CategoryID)
	}
	if filter.IsAvailable != nil {
		query = query.Where("is_available = ?", *filter.IsAvailable)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"id IN (SELECT menu_item_id FROM menu_item_translations WHERE (field = 'name' OR field = 'description') AND value ILIKE ?)",
			search,
		)
	}
	if filter.MinPrice != nil {
		query = query.Where("base_price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("base_price <= ?", *filter.MaxPrice)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Preload("Translations").
		Preload("Images").
		Order(buildOrderClause(filter.SortBy, filter.SortDir)).
		Offset(offset).Limit(filter.Limit).
		Find(&items).Error

	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormMenuRepository) BulkUpdateSortOrder(ctx context.Context, storeID uuid.UUID, items []SortOrderItem) (int64, error) {
	if len(items) == 0 {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			result := tx.Model(&models.MenuItem{}).
				Where("id = ? AND store_id = ? AND deleted_at IS NULL", item.ID, storeID).
				Update("sort_order", item.SortOrder)
			if result.Error != nil {
				return result.Error
			}
			count += result.RowsAffected
		}
		return nil
	})
	return count, err
}

func (r *gormMenuRepository) HardDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.MenuItem{}, id).Error
}
