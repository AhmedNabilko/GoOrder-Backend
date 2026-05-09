package dto

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type SortParams struct {
	SortBy  string `json:"sort_by,omitempty" query:"sort_by"`
	SortDir string `json:"sort_dir,omitempty" query:"sort_dir" validate:"omitempty,oneof=asc desc ASC DESC"`
}

func (s *SortParams) GetSortDir() string {
	if strings.EqualFold(s.SortDir, "desc") {
		return "DESC"
	}
	return "ASC"
}

// ApplySort applies an ORDER BY clause to the given GORM query.
// allowedFields maps user-facing sort field names to actual DB column names.
// If sort_by is empty or not in allowedFields, no ordering is applied.
// This means the caller (repository) must provide a default order when sort is not requested.
func ApplySort(db *gorm.DB, sortBy, sortDir string, allowedFields map[string]string) *gorm.DB {
	if sortBy == "" {
		return db
	}
	col, ok := allowedFields[sortBy]
	if !ok {
		return db
	}
	dir := "ASC"
	if strings.EqualFold(sortDir, "desc") {
		dir = "DESC"
	}
	return db.Order(fmt.Sprintf("%s %s", col, dir))
}
