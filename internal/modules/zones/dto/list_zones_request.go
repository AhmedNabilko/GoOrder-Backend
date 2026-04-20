package dto

// ListZonesRequest represents query parameters for listing zones.
type ListZonesRequest struct {
	Page   int    `json:"page" example:"1"`
	Limit  int    `json:"limit" example:"20"`
	CityID string `json:"city_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	Q      string `json:"q" example:"Downtown"`
}
