package service

import (
	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/templates"
)

// TemplateService provides access to the embedded template ZIP archive.
type TemplateService struct{}

// NewTemplateService creates a new TemplateService.
func NewTemplateService() *TemplateService {
	return &TemplateService{}
}

// GetTemplateArchive reads and returns the embedded ZIP file contents.
func (s *TemplateService) GetTemplateArchive() ([]byte, error) {
	return templates.Archive.ReadFile("templates.zip")
}
