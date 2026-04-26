package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

type AnalyticsScope struct {
	ScopeType  string  `json:"scope_type"`
	ScopeID    *string `json:"scope_id,omitempty"`
	AccessRole string  `json:"access_role"`
}

type AnalyticsPeriod struct {
	RangeKey    string    `json:"range_key"`
	FromDate    time.Time `json:"from_date"`
	ToDate      time.Time `json:"to_date"`
	CompareMode string    `json:"compare_mode"`
	Granularity string    `json:"granularity"`
}

type BaseAnalyticsModel struct {
	models.BaseModel
}

type StoreAnalytics struct {
	BaseAnalyticsModel
	StoreID     uuid.UUID `gorm:"index;not null" json:"store_id"`
	PeriodStart time.Time `gorm:"not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"not null" json:"period_end"`
	Orders      int       `gorm:"not null" json:"orders"`
	Revenue     float64   `gorm:"not null" json:"revenue"`
	Customers   int       `gorm:"not null" json:"customers"`
	CancelRate  float64   `gorm:"not null" json:"cancel_rate"`
}

func (StoreAnalytics) TableName() string {
	return "store_analytics"
}

type PlatformAnalytics struct {
	BaseAnalyticsModel
	PeriodStart time.Time `gorm:"not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"not null" json:"period_end"`
	Orders      int       `gorm:"not null" json:"orders"`
	Revenue     float64   `gorm:"not null" json:"revenue"`
	Customers   int       `gorm:"not null" json:"customers"`
	Stores      int       `gorm:"not null" json:"stores"`
	CancelRate  float64   `gorm:"not null" json:"cancel_rate"`
}

func (PlatformAnalytics) TableName() string {
	return "platform_analytics"
}