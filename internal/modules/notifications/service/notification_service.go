package service

import (
	"context"

	"github.com/google/uuid"
	notifmodels "github.com/robaa12/goorder-backend/internal/modules/notifications/models"
	"github.com/robaa12/goorder-backend/internal/modules/notifications/repository"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	userRepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/fcm"
)

// NotificationService handles push notifications via FCM
type NotificationService struct {
	repo         *repository.NotificationRepository
	fcm          *fcm.Client
	fcmTokenRepo *userRepo.FCMTokenRepository
}

// NewNotificationService creates a new notification service
func NewNotificationService(repo *repository.NotificationRepository, fcmClient *fcm.Client, fcmTokenRepo *userRepo.FCMTokenRepository) *NotificationService {
	return &NotificationService{
		repo:         repo,
		fcm:          fcmClient,
		fcmTokenRepo: fcmTokenRepo,
	}
}

// RegisterToken adds an FCM token to user's device list
// @Summary Register token
// @Description Add FCM token to user's device list ($addToSet pattern)
func (s *NotificationService) RegisterToken(ctx context.Context, userID uuid.UUID, token, platform, deviceName string) error {
	// Check if token already exists for this user
	existing, err := s.fcmTokenRepo.FindByUserAndToken(ctx, userID, token)
	if err != nil {
		return err
	}
	if existing != nil {
		// Token already exists, update last active time
		return s.fcmTokenRepo.UpdateLastActive(ctx, userID, token)
	}

	// Create new token record
	fcmToken := &usermodels.UserFCMToken{
		UserID:     userID,
		Token:      token,
		Platform:   platform,
		DeviceName: deviceName,
	}

	return s.fcmTokenRepo.Create(ctx, fcmToken)
}

// UnregisterToken removes an FCM token from user's device list
// @Summary Unregister token
// @Description Remove FCM token from user's device list ($pull pattern)
func (s *NotificationService) UnregisterToken(ctx context.Context, userID uuid.UUID, token string) error {
	return s.fcmTokenRepo.DeleteByToken(ctx, userID, token)
}

// GetTokensForUser retrieves all FCM tokens for a user
// @Summary Get user tokens
// @Description Get all FCM tokens for a user (similar to getTokensForUser in Node.js)
func (s *NotificationService) GetTokensForUser(ctx context.Context, userID uuid.UUID) ([]string, error) {
	return s.fcmTokenRepo.GetTokensForUser(ctx, userID)
}

// SendToUser sends a push notification to user
// @Summary Send to user
// @Description Send push notification to all user's devices
func (s *NotificationService) SendToUser(ctx context.Context, userID uuid.UUID, title, body string, data map[string]any) error {
	tokens, err := s.GetTokensForUser(ctx, userID)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}

	payload := fcm.NotificationPayload{
		Title: title,
		Body:  body,
		Data:  data,
	}

	err = s.fcm.SendToMultiple(ctx, tokens, payload)
	if err != nil {
		return err
	}

	notif := &notifmodels.Notification{
		ID:     uuid.New(),
		UserID: userID,
		Title:  title,
		Body:   body,
		Status: notifmodels.NotificationStatusSent,
	}
	if err := s.repo.Create(notif); err != nil {
		return err
	}
	return nil
}

// NotifyOrderStatus sends order status notification
// @Summary Notify order status
// @Description Send order status update notification (notifyOrderStatus in Node.js)
func (s *NotificationService) NotifyOrderStatus(ctx context.Context, orderID, userID uuid.UUID, status string) error {
	return s.SendToUser(ctx, userID, "Order update", "Your order is now "+status, map[string]any{"order_id": orderID.String()})
}

// NotifyOffer sends offer notification via topic
// @Summary Notify offer
// @Description Send notification to offer topic (notifyOffer in Node.js)
func (s *NotificationService) NotifyOffer(ctx context.Context, offerID string, title, body string) error {
	return s.fcm.SendToTopic(ctx, "offer_"+offerID, fcm.NotificationPayload{Title: title, Body: body})
}

// SendToTopic sends notification to a topic
// @Summary Send to topic
// @Description Send notification to FCM topic
func (s *NotificationService) SendToTopic(ctx context.Context, topic string, title, body string) error {
	return s.fcm.SendToTopic(ctx, topic, fcm.NotificationPayload{Title: title, Body: body})
}
