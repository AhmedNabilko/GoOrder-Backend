package dto

type CampaignLifecycleActionRequest struct {
	Reason *string `json:"reason,omitempty"`
}

type CampaignLifecycleResponse struct {
	CampaignID string `json:"campaign_id"`
	Status     string `json:"status"`
}
