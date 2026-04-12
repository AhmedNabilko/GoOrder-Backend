package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/update/dto"
	"github.com/robaa12/goorder-backend/internal/modules/update/models"
	"github.com/robaa12/goorder-backend/internal/modules/update/repository"
)

// UpdateService defines the business logic interface for the update module.
type UpdateService interface {
	CheckUpdate(ctx context.Context, req *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error)
	UpsertConfiguration(ctx context.Context, appKey string, adminID uuid.UUID, req *dto.UpsertUpdateConfigRequest) (*dto.UpdateConfigResponse, error)
	GetConfiguration(ctx context.Context, appKey string) (*dto.UpdateConfigResponse, error)
	ListConfigurations(ctx context.Context) ([]dto.UpdateConfigResponse, error)
}

// updateService is the concrete implementation.
type updateService struct {
	repo repository.UpdateRepository
}

// NewUpdateService creates a new updateService.
func NewUpdateService(repo repository.UpdateRepository) UpdateService {
	return &updateService{repo: repo}
}

// ─── CheckUpdate ────────────────────────────────────────────────────────────

// CheckUpdate evaluates whether a mobile client needs an update.
func (s *updateService) CheckUpdate(ctx context.Context, req *dto.CheckUpdateRequest) (*dto.CheckUpdateResponse, error) {
	// Validate semver format
	if !IsValidSemver(req.CurrentVersion) {
		return nil, apperrors.BadRequest("Invalid semantic version format, expected major.minor.patch", nil)
	}

	// Look up the application
	app, err := s.repo.GetAppByKey(ctx, req.AppKey)
	if err != nil {
		return nil, apperrors.NotFound("Unknown application key", err)
	}

	// Fetch the active configuration for this app
	cfg, err := s.repo.GetConfigByAppID(ctx, app.ID)
	if err != nil {
		// No configuration means no update available
		return &dto.CheckUpdateResponse{
			UpdateAvailable: false,
			UpdateRequired:  false,
		}, nil
	}

	// If updates are disabled, no update
	if !cfg.UpdateEnabled {
		return &dto.CheckUpdateResponse{
			UpdateAvailable: false,
			UpdateRequired:  false,
		}, nil
	}

	// Compare versions: cmp > 0 means latest > current (update available)
	cmp, err := CompareSemver(cfg.LatestVersion, req.CurrentVersion)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to compare versions", err)
	}

	updateAvailable := cmp > 0
	updateRequired := updateAvailable && cfg.UpdateType == models.UpdateTypeRequired

	resp := &dto.CheckUpdateResponse{
		UpdateAvailable: updateAvailable,
		UpdateRequired:  updateRequired,
	}

	if updateAvailable {
		resp.TargetVersion = cfg.LatestVersion
		resp.Message = cfg.UpdateMessage
	}

	return resp, nil
}

// ─── UpsertConfiguration ────────────────────────────────────────────────────

// UpsertConfiguration creates or updates the update config for an app key.
func (s *updateService) UpsertConfiguration(ctx context.Context, appKey string, adminID uuid.UUID, req *dto.UpsertUpdateConfigRequest) (*dto.UpdateConfigResponse, error) {
	// Validate semver
	if !IsValidSemver(req.LatestVersion) {
		return nil, apperrors.BadRequest("Invalid semantic version format, expected major.minor.patch", nil)
	}

	// Validate update_type enum
	if req.UpdateType != string(models.UpdateTypeOptional) && req.UpdateType != string(models.UpdateTypeRequired) {
		return nil, apperrors.BadRequest("update_type must be 'optional' or 'required'", nil)
	}

	// Get or create application by key so admin upsert supports any app key string.
	app, err := s.repo.GetOrCreateAppByKey(ctx, appKey)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to resolve application key", err)
	}

	now := time.Now().UTC()
	cfg := &models.UpdateConfiguration{
		AppID:         app.ID,
		LatestVersion: req.LatestVersion,
		UpdateEnabled: *req.UpdateEnabled,
		UpdateType:    models.UpdateType(req.UpdateType),
		UpdateMessage: req.UpdateMessage,
		LastUpdatedAt: now,
		UpdatedBy:     adminID,
	}

	if err := s.repo.UpsertConfig(ctx, cfg); err != nil {
		return nil, apperrors.InternalServerError("Failed to save update configuration", err)
	}

	// Fetch fresh to get the ID and timestamps
	saved, err := s.repo.GetConfigByAppID(ctx, app.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch saved configuration", err)
	}

	return toConfigResponse(appKey, saved), nil
}

// ─── GetConfiguration ───────────────────────────────────────────────────────

// GetConfiguration returns the update config for a given app key.
func (s *updateService) GetConfiguration(ctx context.Context, appKey string) (*dto.UpdateConfigResponse, error) {
	app, err := s.repo.GetAppByKey(ctx, appKey)
	if err != nil {
		return nil, apperrors.NotFound("Unknown application key", err)
	}

	cfg, err := s.repo.GetConfigByAppID(ctx, app.ID)
	if err != nil {
		return nil, apperrors.NotFound("No update configuration found for this application", err)
	}

	return toConfigResponse(appKey, cfg), nil
}

// ─── ListConfigurations ─────────────────────────────────────────────────────

// ListConfigurations returns all active update configurations.
func (s *updateService) ListConfigurations(ctx context.Context) ([]dto.UpdateConfigResponse, error) {
	configs, err := s.repo.GetAllConfigs(ctx)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list update configurations", err)
	}

	resp := make([]dto.UpdateConfigResponse, 0, len(configs))
	for i := range configs {
		resp = append(resp, *toConfigResponse(configs[i].AppKey, &configs[i]))
	}
	return resp, nil
}

// ─── Helpers ────────────────────────────────────────────────────────────────

// IsValidSemver checks that version matches strict major.minor.patch format.
func IsValidSemver(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		// Must be non-negative integer with no leading zeros (except "0" itself)
		if len(p) > 1 && p[0] == '0' {
			return false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

// ParseSemver parses a major.minor.patch string into three integers.
func ParseSemver(version string) (major, minor, patch int, err error) {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("invalid semver: %s", version)
	}
	major, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid major version: %s", parts[0])
	}
	minor, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid minor version: %s", parts[1])
	}
	patch, err = strconv.Atoi(parts[2])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid patch version: %s", parts[2])
	}
	return major, minor, patch, nil
}

// CompareSemver compares two semantic versions.
// Returns:
//
//	1  if a > b
//	0  if a == b
//	-1 if a < b
func CompareSemver(a, b string) (int, error) {
	aMajor, aMinor, aPatch, err := ParseSemver(a)
	if err != nil {
		return 0, err
	}
	bMajor, bMinor, bPatch, err := ParseSemver(b)
	if err != nil {
		return 0, err
	}

	if aMajor != bMajor {
		if aMajor > bMajor {
			return 1, nil
		}
		return -1, nil
	}
	if aMinor != bMinor {
		if aMinor > bMinor {
			return 1, nil
		}
		return -1, nil
	}
	if aPatch != bPatch {
		if aPatch > bPatch {
			return 1, nil
		}
		return -1, nil
	}
	return 0, nil
}

// toConfigResponse converts an UpdateConfiguration model to a DTO response.
func toConfigResponse(appKey string, cfg *models.UpdateConfiguration) *dto.UpdateConfigResponse {
	return &dto.UpdateConfigResponse{
		AppKey:        appKey,
		UpdateEnabled: cfg.UpdateEnabled,
		LatestVersion: cfg.LatestVersion,
		UpdateType:    string(cfg.UpdateType),
		UpdateMessage: cfg.UpdateMessage,
		LastUpdatedAt: cfg.LastUpdatedAt,
	}
}
