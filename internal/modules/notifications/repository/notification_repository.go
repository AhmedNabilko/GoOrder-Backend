package repository

import (
	"github.com/robaa12/goorder-backend/internal/modules/notifications/models"
	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(notif *models.Notification) error {
	return r.db.Create(notif).Error
}
