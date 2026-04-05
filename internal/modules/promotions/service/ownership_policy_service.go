package service

import (
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

type OwnershipPolicyService interface {
	ValidateCampaignOwnership(actorRole string, ownerType models.OwnerType, scopeType models.ScopeType) error
}

type ownershipPolicyService struct{}

func NewOwnershipPolicyService() OwnershipPolicyService {
	return &ownershipPolicyService{}
}

func (s *ownershipPolicyService) ValidateCampaignOwnership(actorRole string, ownerType models.OwnerType, scopeType models.ScopeType) error {
	if ownerType == models.OwnerTypeSystemAdmin && actorRole != "admin" {
		return apperrors.ErrInsufficientPermissions
	}
	if ownerType == models.OwnerTypeSystemAdmin && scopeType != models.ScopeTypeApplicationWide {
		return apperrors.BadRequest("System admin campaigns must be application-wide", nil)
	}
	if ownerType == models.OwnerTypeStoreOwner && scopeType != models.ScopeTypeStoreScoped {
		return apperrors.BadRequest("Store owner campaigns must be store-scoped", nil)
	}
	return nil
}
