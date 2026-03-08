package s3

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

type S3Service struct {
	bucketName string
	region     string
}

func NewS3Service(cfg *config.AWSConfig) (*S3Service, error) {
	region := cfg.Region
	if region == "" {
		region = "us-east-1"
	}

	if cfg.S3BucketName == "" {
		logger.Warn("S3 bucket is not configured, using local placeholder URLs")
	}

	logger.Warn("AWS SDK is not available in go.mod; using S3 stub service")

	return &S3Service{
		bucketName: cfg.S3BucketName,
		region:     region,
	}, nil
}

func (s *S3Service) UploadFile(_ context.Context, key string, _ io.Reader, _ string) (string, error) {
	bucket := strings.TrimSpace(s.bucketName)
	if bucket == "" {
		bucket = "local-bucket"
	}

	// TODO: implement real S3 upload
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", bucket, s.region, key), nil
}

func (s *S3Service) DeleteFile(_ context.Context, _ string) error {
	// TODO: implement real S3 delete
	return nil
}
