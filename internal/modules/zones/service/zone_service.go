package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	cityrepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"github.com/robaa12/goorder-backend/internal/modules/zones/dto"
	zonesmodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
	zonerepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
)

// ZoneService defines business logic for zones.
type ZoneService interface {
	Create(ctx context.Context, req *dto.CreateZoneRequest) (*dto.ZoneResponse, error)
}

type zoneService struct {
	repo     zonerepo.ZoneRepository
	cityRepo cityrepo.CityRepository
}

// NewZoneService constructs a ZoneService.
func NewZoneService(repo zonerepo.ZoneRepository, cityRepo cityrepo.CityRepository) ZoneService {
	return &zoneService{repo: repo, cityRepo: cityRepo}
}

// Create validates the input, ensures the referenced city exists, creates the zone and
// returns a ZoneResponse containing the created record (including city_id).
func (s *zoneService) Create(ctx context.Context, req *dto.CreateZoneRequest) (*dto.ZoneResponse, error) {
	// parse and validate city id
	cityUUID, err := uuid.Parse(req.CityID)
	if err != nil {
		return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, err)
	}

	// ensure city exists
	_, err = s.cityRepo.GetByID(ctx, cityUUID)
	if err != nil {
		return nil, apperrors.NewAppError("zone.invalid_city", "City not found or invalid", http.StatusBadRequest, err)
	}

	// build model
	z := &zonesmodels.Zone{
		Name:      req.Name,
		CityID:    cityUUID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	}

	if err := s.repo.Create(ctx, z); err != nil {
		return nil, apperrors.InternalServerError("Failed to create zone", err)
	}

	resp := &dto.ZoneResponse{
		ID:        z.ID.String(),
		Name:      z.Name,
		CityID:    z.CityID.String(),
		Latitude:  z.Latitude,
		Longitude: z.Longitude,
		CreatedAt: z.CreatedAt,
		UpdatedAt: z.UpdatedAt,
	}

	return resp, nil
}
