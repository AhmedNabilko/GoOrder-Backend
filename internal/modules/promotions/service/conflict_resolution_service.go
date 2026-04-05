package service

import "sort"

type CandidateOffer struct {
	CampaignID string
	Value      float64
	Source     string
}

type ConflictResolutionService interface {
	SelectHighestValueOffer(candidates []CandidateOffer) *CandidateOffer
}

type conflictResolutionService struct{}

func NewConflictResolutionService() ConflictResolutionService {
	return &conflictResolutionService{}
}

func (s *conflictResolutionService) SelectHighestValueOffer(candidates []CandidateOffer) *CandidateOffer {
	if len(candidates) == 0 {
		return nil
	}
	sorted := make([]CandidateOffer, len(candidates))
	copy(sorted, candidates)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Value == sorted[j].Value {
			return sorted[i].CampaignID < sorted[j].CampaignID
		}
		return sorted[i].Value > sorted[j].Value
	})
	return &sorted[0]
}
