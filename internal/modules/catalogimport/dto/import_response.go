package dto

// ImportResult is returned on successful catalog import (201 Created).
type ImportResult struct {
	Created        CreatedSummary `json:"created"`
	SkippedHandles []string       `json:"skipped_handles"`
	FailedImages   []FailedImage  `json:"failed_images"`
}

// CreatedSummary counts how many entities were created by type.
type CreatedSummary struct {
	Items        int `json:"items"`
	Groups       int `json:"groups"`
	Values       int `json:"values"`
	Translations int `json:"translations"`
	Images       int `json:"images"`
}

// FailedImage records an image URL that could not be downloaded/uploaded.
type FailedImage struct {
	ItemHandle string `json:"item_handle"`
	URL        string `json:"url"`
	Reason     string `json:"reason"`
}

// ValidationError is returned when CSV validation fails (400 Bad Request).
type ValidationError struct {
	File   string `json:"file"`
	Row    int    `json:"row"`
	Handle string `json:"handle"`
	Issue  string `json:"issue"`
}

// ImportErrorResponse is the 400 response body containing all validation errors.
type ImportErrorResponse struct {
	Errors []ValidationError `json:"errors"`
}
