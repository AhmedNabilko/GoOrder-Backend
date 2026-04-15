package bunny

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

type BunnyService struct {
	cfg    *config.BunnyConfig
	client *http.Client
}

func NewBunnyService(cfg *config.BunnyConfig) (*BunnyService, error) {
	return &BunnyService{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}, nil
}

func (s *BunnyService) UploadFile(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	requestURL, err := s.buildStorageURL(key)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, requestURL, body)
	if err != nil {
		return "", fmt.Errorf("failed to create Bunny upload request: %w", err)
	}

	req.Header.Set("AccessKey", s.cfg.APIKey)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		logger.Error(err, fmt.Sprintf("[Bunny] upload request failed: %s", requestURL))
		return "", fmt.Errorf("failed to upload file to Bunny storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return "", fmt.Errorf("Bunny storage upload failed: status=%d", resp.StatusCode)
	}

	cdnURL, err := s.buildCDNURL(key)
	if err != nil {
		return "", err
	}

	return cdnURL, nil
}

func (s *BunnyService) DeleteFile(ctx context.Context, key string) error {
	requestURL, err := s.buildStorageURL(key)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, requestURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create Bunny delete request: %w", err)
	}

	req.Header.Set("AccessKey", s.cfg.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete file from Bunny storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("Bunny storage delete failed: status=%d", resp.StatusCode)
	}

	return nil
}

func (s *BunnyService) buildStorageURL(key string) (string, error) {
	if key == "" {
		return "", fmt.Errorf("storage key cannot be empty")
	}

	zone := strings.Trim(s.cfg.StorageZone, "/")
	prefix := strings.Trim(s.cfg.StorageKey, "/")
	relative := strings.Trim(key, "/")
	segments := []string{zone}
	if prefix != "" {
		segments = append(segments, prefix)
	}
	segments = append(segments, relative)

	urlPath := path.Join(segments...)
	storageURL := &url.URL{
		Scheme: "https",
		Host:   "storage.bunnycdn.com",
		Path:   urlPath,
	}

	return storageURL.String(), nil
}

func (s *BunnyService) buildCDNURL(key string) (string, error) {
	if key == "" {
		return "", fmt.Errorf("storage key cannot be empty")
	}

	zone := strings.Trim(s.cfg.StorageZone, "/")
	prefix := strings.Trim(s.cfg.StorageKey, "/")
	relative := strings.Trim(key, "/")
	segments := []string{}
	if prefix != "" {
		segments = append(segments, prefix)
	}
	segments = append(segments, relative)

	cdnPath := path.Join(segments...)
	cdnURL := fmt.Sprintf("https://%s.b-cdn.net/%s", zone, cdnPath)
	return cdnURL, nil
}
