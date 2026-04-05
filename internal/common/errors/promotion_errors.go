package errors

import "net/http"

var (
	ErrPromotionCampaignNotFound = NewAppError("promotion.campaign_not_found", "Promotion campaign not found", http.StatusNotFound, nil)
	ErrPromotionInvalidState     = NewAppError("promotion.invalid_state", "Invalid promotion campaign state transition", http.StatusBadRequest, nil)
	ErrPromotionForbiddenScope   = NewAppError("promotion.forbidden_scope", "You do not have permission to manage this promotion scope", http.StatusForbidden, nil)
	ErrPromotionCapReached       = NewAppError("promotion.cap_reached", "Promotion cap has been reached", http.StatusConflict, nil)
	ErrPromotionIneligible       = NewAppError("promotion.ineligible", "Promotion is not eligible for this checkout", http.StatusUnprocessableEntity, nil)
)
