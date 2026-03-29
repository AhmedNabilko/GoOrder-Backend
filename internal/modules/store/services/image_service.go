package services

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	s3pkg "github.com/robaa12/goorder-backend/internal/pkg/s3"
)

// ImageService handles image upload validation and processing
type ImageService struct {
	s3Service *s3pkg.S3Service
}

// NewImageService creates a new ImageService
func NewImageService(s3Service *s3pkg.S3Service) *ImageService {
	return &ImageService{
		s3Service: s3Service,
	}
}

const (
	// MaxImageSize is 5MB
	MaxImageSize = 5 * 1024 * 1024

	// Image type constants
	ImageTypeLogo  = "logo"
	ImageTypeCover = "cover"
)

var (
	// AllowedImageTypes defines the allowed MIME types
	AllowedImageTypes = map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/webp": true,
	}

	// AllowedExtensions defines allowed file extensions
	AllowedExtensions = map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}
)

// ValidateImage validates an uploaded image file
func (s *ImageService) ValidateImage(file *multipart.FileHeader) error {
	// Check file size
	if file.Size > MaxImageSize {
		return errors.BadRequest(
			fmt.Sprintf("Image size must be less than %dMB", MaxImageSize/(1024*1024)),
			nil,
		)
	}

	// Check extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !AllowedExtensions[ext] {
		return errors.BadRequest(
			"Invalid file type. Allowed types: JPG, JPEG, PNG, WEBP",
			nil,
		)
	}

	// Check MIME type by reading file content
	src, err := file.Open()
	if err != nil {
		return errors.InternalServerError("Failed to open uploaded file", err)
	}
	defer src.Close()

	// Read first 512 bytes to detect MIME type
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return errors.InternalServerError("Failed to read file content", err)
	}

	// Detect content type
	contentType := http.DetectContentType(buffer)
	if !AllowedImageTypes[contentType] {
		return errors.BadRequest(
			fmt.Sprintf("Invalid image type: %s. Allowed types: JPG, JPEG, PNG, WEBP", contentType),
			nil,
		)
	}

	return nil
}

// UploadStoreImage uploads a store image (logo or cover) to S3
func (s *ImageService) UploadStoreImage(ctx context.Context, file *multipart.FileHeader, storeID uuid.UUID, imageType string) (string, error) {
	// Validate image
	if err := s.ValidateImage(file); err != nil {
		return "", err
	}

	// Generate unique filename
	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("stores/%s/%s_%s%s", storeID, imageType, uuid.New().String(), ext)

	// Open file
	src, err := file.Open()
	if err != nil {
		return "", errors.InternalServerError("Failed to open uploaded file", err)
	}
	defer src.Close()

	// Detect content type
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return "", errors.InternalServerError("Failed to read file content", err)
	}
	contentType := http.DetectContentType(buffer)

	// Reset file pointer to beginning
	src.Close()
	src, err = file.Open()
	if err != nil {
		return "", errors.InternalServerError("Failed to reopen file", err)
	}
	defer src.Close()

	// Upload to S3
	url, err := s.s3Service.UploadFile(ctx, filename, src, contentType)
	if err != nil {
		return "", errors.InternalServerError("Failed to upload image", err)
	}

	return url, nil
}

// UploadImage uploads an image to S3 with custom path
func (s *ImageService) UploadImage(ctx context.Context, file *multipart.FileHeader, pathPrefix string) (string, error) {
	if err := s.ValidateImage(file); err != nil {
		return "", err
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("%s/%s%s", pathPrefix, uuid.New().String(), ext)

	src, err := file.Open()
	if err != nil {
		return "", errors.InternalServerError("Failed to open uploaded file", err)
	}
	defer src.Close()

	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return "", errors.InternalServerError("Failed to read file content", err)
	}
	contentType := http.DetectContentType(buffer)

	src.Close()
	src, err = file.Open()
	if err != nil {
		return "", errors.InternalServerError("Failed to reopen file", err)
	}
	defer src.Close()

	url, err := s.s3Service.UploadFile(ctx, filename, src, contentType)
	if err != nil {
		return "", errors.InternalServerError("Failed to upload image", err)
	}

	return url, nil
}

// DeleteStoreImage deletes a store image from S3
func (s *ImageService) DeleteStoreImage(ctx context.Context, imageURL string) error {
	// Extract key from URL
	// URL format: https://pub-xxx.r2.dev/stores/uuid/type_uuid.ext
	// We need: stores/uuid/type_uuid.ext

	if imageURL == "" {
		return nil // Nothing to delete
	}

	// Extract the key from the URL
	parts := strings.Split(imageURL, "/")
	if len(parts) < 3 {
		return errors.BadRequest("Invalid image URL format", nil)
	}

	// Get the last 3 parts (stores/uuid/filename)
	key := strings.Join(parts[len(parts)-3:], "/")

	// Delete from S3
	if err := s.s3Service.DeleteFile(ctx, key); err != nil {
		return errors.InternalServerError("Failed to delete image", err)
	}

	return nil
}

// ExtractImageKey extracts the S3 key from a public URL
func (s *ImageService) ExtractImageKey(imageURL string) string {
	if imageURL == "" {
		return ""
	}

	// Extract the key from the URL
	parts := strings.Split(imageURL, "/")
	if len(parts) < 3 {
		return ""
	}

	// Get the last 3 parts (stores/uuid/filename)
	return strings.Join(parts[len(parts)-3:], "/")
}
