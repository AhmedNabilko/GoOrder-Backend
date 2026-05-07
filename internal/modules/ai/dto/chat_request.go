package dto

// ChatRequest is the request body for POST /api/v1/ai/chat.
// conversation_id is optional — omit to start a new conversation.
// idempotency_key is read from the X-Idempotency-Key header by the handler.
type ChatRequest struct {
	ConversationID string `json:"conversation_id,omitempty" validate:"omitempty,uuid"`
	Message        string `json:"message"                  validate:"required,min=1,max=2000"`
	CityID         string `json:"city_id,omitempty"        validate:"omitempty,uuid"`
	IdempotencyKey string `json:"idempotency_key,omitempty" validate:"omitempty,max=128"`
}
