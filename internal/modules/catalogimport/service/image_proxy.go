package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/dto"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

// ImageProxy downloads product images from URLs and uploads them to object storage.
type ImageProxy struct {
	storage    storage.StorageBackend
	maxWorkers int
}

// NewImageProxy creates a new ImageProxy.
func NewImageProxy(storageBackend storage.StorageBackend) *ImageProxy {
	return &ImageProxy{
		storage:    storageBackend,
		maxWorkers: 10,
	}
}

// ImageResult holds the result of processing a single image.
type ImageResult struct {
	ItemHandle  string
	OriginalURL string
	S3URL       string
	Err         error
}

// DownloadAndUpload concurrently downloads images from item rows and uploads to object storage.
// Returns a map of handle -> storage URL and a list of failed images.
// Failed images are collected, not fatal.
func (p *ImageProxy) DownloadAndUpload(ctx context.Context, storeID uuid.UUID, items []dto.ItemRow) (map[string]string, []dto.FailedImage) {
	type imageJob struct {
		handle string
		url    string
	}

	// Collect items with image URLs
	var jobs []imageJob
	for _, item := range items {
		if strings.TrimSpace(item.ImageURL) != "" {
			jobs = append(jobs, imageJob{handle: item.Handle, url: item.ImageURL})
		}
	}

	if len(jobs) == 0 {
		return nil, nil
	}

	results := make(chan ImageResult, len(jobs))
	var mu sync.Mutex
	succeeded := make(map[string]string)
	var failed []dto.FailedImage

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(p.maxWorkers)

	for _, job := range jobs {
		job := job
		g.Go(func() error {
			s3URL, err := p.processImage(gCtx, storeID, job.handle, job.url)
			mu.Lock()
			if err != nil {
				failed = append(failed, dto.FailedImage{
					ItemHandle: job.handle,
					URL:        job.url,
					Reason:     err.Error(),
				})
			} else {
				succeeded[job.handle] = s3URL
			}
			mu.Unlock()
			results <- ImageResult{
				ItemHandle:  job.handle,
				OriginalURL: job.url,
				S3URL:       s3URL,
				Err:         err,
			}
			return nil // Never fail the errgroup for individual image failures
		})
	}

	// Wait for all goroutines and drain results
	go func() {
		_ = g.Wait()
		close(results)
	}()

	for range results {
		// Drain channel
	}

	return succeeded, failed
}

// processImage downloads a single image and uploads it to storage.
func (p *ImageProxy) processImage(ctx context.Context, storeID uuid.UUID, handle, imageURL string) (string, error) {
	// Download image
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	// Determine content type
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		// Read first 512 bytes to detect content type
		buf := make([]byte, 512)
		n, _ := resp.Body.Read(buf)
		contentType = http.DetectContentType(buf[:n])
		// Create a new reader that includes the peeked bytes
		resp.Body = io.NopCloser(io.MultiReader(
			io.Reader(strings.NewReader(string(buf[:n]))),
			resp.Body,
		))
	}

	// Determine file extension
	ext := p.getExtension(imageURL, contentType)

	// Generate S3 key
	filename := fmt.Sprintf("catalog-import/%s/%s%s", storeID, uuid.New().String(), ext)

	// Upload to storage backend
	url, err := p.storage.UploadFile(ctx, filename, resp.Body, contentType)
	if err != nil {
		return "", fmt.Errorf("S3 upload failed: %w", err)
	}

	return url, nil
}

// getExtension determines the file extension from URL or content type.
func (p *ImageProxy) getExtension(url, contentType string) string {
	ext := filepath.Ext(url)
	if ext != "" {
		return ext
	}

	switch contentType {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".jpg"
	}
}
