package events

import (
	"github.com/google/uuid"
)

type EventType string

const (
	EventOrderPlaced       EventType = "order.placed"
	EventOrderConfirmed   EventType = "order.confirmed"
	EventOrderDelivered   EventType = "order.delivered"
	EventOrderCancelled   EventType = "order.cancelled"
	EventPromotionNew     EventType = "promotion.new"
)

type Event struct {
	Type   EventType       `json:"type"`
	UserID uuid.UUID     `json:"user_id"`
	Data   map[string]any `json:"data"`
}

func NewEvent(eventType EventType, userID uuid.UUID, data map[string]any) *Event {
	return &Event{
		Type:   eventType,
		UserID: userID,
		Data:   data,
	}
}