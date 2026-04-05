package service

import "context"

type FirstOrderEligibilityService interface {
	IsEligibleForFirstOrderOffer(ctx context.Context, customerID string) (bool, error)
}

type firstOrderEligibilityService struct{}

func NewFirstOrderEligibilityService() FirstOrderEligibilityService {
	return &firstOrderEligibilityService{}
}

func (s *firstOrderEligibilityService) IsEligibleForFirstOrderOffer(ctx context.Context, customerID string) (bool, error) {
	_ = ctx
	_ = customerID
	return true, nil
}
