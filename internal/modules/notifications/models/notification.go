package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/pkg/events"
)

type NotificationStatus string

const (
	NotificationStatusSent NotificationStatus = "sent"
)

type Notification struct {
	ID     uuid.UUID          `gorm:"type:uuid;primaryKey"`
	UserID uuid.UUID          `gorm:"type:uuid;index"`
	Type   events.EventType   `gorm:"type:varchar(50)"`
	Title  string             `gorm:"type:varchar(255)"`
	Body   string             `gorm:"type:varchar(500)"`
	Status NotificationStatus `gorm:"type:varchar(20)"`

	CreatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Notification) TableName() string {
	return "notifications"
}
