package dto

// ItemRow represents a single row parsed from items.csv.
type ItemRow struct {
	RowNumber      int      `json:"row_number"`
	Handle         string   `json:"handle"`
	CategorySlug   string   `json:"category_slug"`
	PriceBase      float64  `json:"price_base"`
	PriceCompareAt *float64 `json:"price_compare_at,omitempty"`
	IsActive       bool     `json:"is_active"`
	SortOrder      int      `json:"sort_order"`
	ImageURL       string   `json:"image_url,omitempty"`
}

// ModifierGroupRow represents a single row parsed from modifier_groups.csv.
type ModifierGroupRow struct {
	RowNumber    int    `json:"row_number"`
	Handle       string `json:"handle"`
	ItemHandle   string `json:"item_handle"`
	ModifierType string `json:"modifier_type"` // "Variant" or "Option"
	MinSelect    int    `json:"min_select"`
	MaxSelect    *int   `json:"max_select,omitempty"`
	SortOrder    int    `json:"sort_order"`
}

// ModifierValueRow represents a single row parsed from modifier_values.csv.
type ModifierValueRow struct {
	RowNumber       int     `json:"row_number"`
	Handle          string  `json:"handle"`
	GroupHandle     string  `json:"group_handle"`
	PriceAdjustment float64 `json:"price_adjustment"`
	IsAvailable     bool    `json:"is_available"`
	SortOrder       int     `json:"sort_order"`
}

// TranslationRow represents a single row parsed from translations.csv.
type TranslationRow struct {
	RowNumber   int    `json:"row_number"`
	Handle      string `json:"handle"`
	Lang        string `json:"lang"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// ParsedCSV holds all CSV data after parsing.
type ParsedCSV struct {
	Items        []ItemRow
	Groups       []ModifierGroupRow
	Values       []ModifierValueRow
	Translations []TranslationRow
}
