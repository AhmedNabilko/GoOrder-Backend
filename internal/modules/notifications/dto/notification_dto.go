package dto

type RegisterDeviceRequest struct {
	FCMToken   string `json:"fcm_token" validate:"required"`
	Platform   string `json:"platform" validate:"required,oneof=android ios web"`
	DeviceName string `json:"device_name,omitempty" validate:"omitempty,max=100"`
}

type SendNotificationRequest struct {
	UserID string                 `json:"user_id" validate:"required,uuid"`
	Title  string                 `json:"title" validate:"required,max=255"`
	Body   string                 `json:"body" validate:"required,max=500"`
	Data   map[string]interface{} `json:"data,omitempty"`
}
