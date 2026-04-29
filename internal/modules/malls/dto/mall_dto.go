package dto

import (
	"time"

	"github.com/google/uuid"
)

type MallListRequest struct {
	Query      *string    `json:"query,omitempty"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	CityID     *uuid.UUID `json:"city_id,omitempty"`
	ZoneID     *uuid.UUID `json:"zone_id,omitempty"`
	Sort       string     `json:"sort,omitempty"`
	Order      string     `json:"order,omitempty"`
	Page       int        `json:"page,omitempty"`
	Limit      int        `json:"limit,omitempty"`
}

type TranslationInput struct {
	Lang        string `json:"lang" validate:"required,oneof=en ar"`
	Name        string `json:"name" validate:"required,min=1,max=255"`
	Description string `json:"description" validate:"required,min=1,max=2000"`
}

type MallLangTranslation struct {
	Lang        string `json:"lang"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SocialLinkRequest struct {
	Type       string  `json:"type" validate:"required,oneof=facebook instagram tiktok phone custom"`
	Value      string  `json:"value" validate:"required,min=1,max=500"`
	CustomName *string `json:"custom_name,omitempty" validate:"omitempty,max=100"`
}

type MallImageResponse struct {
	ID        uuid.UUID `json:"id"`
	ImageURL  string    `json:"image_url"`
	IsDefault bool      `json:"is_default"`
	SortOrder int       `json:"sort_order"`
}

type SocialLinkResponse struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	Value      string    `json:"value"`
	CustomName *string   `json:"custom_name,omitempty"`
}

type MallResponse struct {
	ID           uuid.UUID              `json:"id"`
	Name         string                 `json:"name"`
	Description  *string                `json:"description,omitempty"`
	CityID       uuid.UUID              `json:"city_id"`
	ZoneID       *uuid.UUID             `json:"zone_id,omitempty"`
	CityName     string                 `json:"city_name"`
	StoresCount  int                    `json:"stores_count"`
	AvgRating    float64                `json:"avg_rating"`
	IsFavorite   bool                   `json:"is_favorite"`
	Categories   []MallAssignedCategory `json:"categories,omitempty"`
	MapURL       *string                `json:"map_url,omitempty"`
	Address      string                 `json:"address"`
	OpeningHours map[string]interface{} `json:"opening_hours,omitempty"`
	Images       []MallImageResponse    `json:"images"`
	SocialLinks  []SocialLinkResponse   `json:"social_links"`
}

type AdminMallResponse struct {
	ID           uuid.UUID              `json:"id"`
	CityID       uuid.UUID              `json:"city_id"`
	ZoneID       *uuid.UUID             `json:"zone_id,omitempty"`
	StoresCount  int                    `json:"stores_count"`
	AvgRating    float64                `json:"avg_rating"`
	Categories   []MallAssignedCategory `json:"categories,omitempty"`
	MapURL       *string                `json:"map_url,omitempty"`
	Address      string                 `json:"address"`
	OpeningHours map[string]interface{} `json:"opening_hours,omitempty"`
	Images       []MallImageResponse    `json:"images"`
	SocialLinks  []SocialLinkResponse   `json:"social_links"`
	Translations []MallLangTranslation  `json:"translations"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

type MallAssignedCategory struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Name string    `json:"name"`
}

type MallStoreResponse struct {
	ID          uuid.UUID              `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	AvgRating   float64                `json:"avg_rating"`
	Categories  []MallAssignedCategory `json:"categories,omitempty"`
	IsOpen      bool                   `json:"is_open"`
	IsFeatured  bool                   `json:"is_featured"`
	LogoURL     *string                `json:"logo_url,omitempty"`
	CoverURL    *string                `json:"cover_url,omitempty"`
}

type MallStoresSummary struct {
	TotalStores   int            `json:"total_stores"`
	OpenStores    int            `json:"open_stores"`
	FeaturedCount int            `json:"featured_count"`
	ByCategory    map[string]int `json:"by_category"`
}

type MallOverviewResponse struct {
	Mall    MallResponse        `json:"mall"`
	Stores  []MallStoreResponse `json:"stores"`
	Summary MallStoresSummary   `json:"summary"`
}
