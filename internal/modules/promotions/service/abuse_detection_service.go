package service

import "context"

type AbuseDetectionService interface {
	ShouldFlag(ctx context.Context, invalidAttempts int, threshold int) bool
}

type abuseDetectionService struct{}

func NewAbuseDetectionService() AbuseDetectionService {
	return &abuseDetectionService{}
}

func (s *abuseDetectionService) ShouldFlag(ctx context.Context, invalidAttempts int, threshold int) bool {
	_ = ctx
	if threshold <= 0 {
		threshold = 1
	}
	return invalidAttempts >= threshold
}
