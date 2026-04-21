package dto

type RegisterDeviceRequest struct {
	FCMToken   string `json:"fcm_token" validate:"required"`
	Platform   string `json:"platform" validate:"required,oneof=android ios web"`
	DeviceName string `json:"device_name,omitempty" validate:"omitempty,max=100"`
}
