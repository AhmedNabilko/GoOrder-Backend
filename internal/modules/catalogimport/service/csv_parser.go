package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/dto"
)

// CSVParseResult holds the parsed CSV data and any structural errors found.
type CSVParseResult struct {
	Data   *dto.ParsedCSV
	Errors []dto.ValidationError
}

// CSVParser parses the four CSV files into row DTOs and detects structural errors.
type CSVParser struct{}

// NewCSVParser creates a new CSVParser.
func NewCSVParser() *CSVParser {
	return &CSVParser{}
}

// ParseAll parses all four CSV readers into a ParsedCSV struct.
// It collects structural validation errors (required fields, types, ranges)
// without stopping on first error.
func (p *CSVParser) ParseAll(
	itemsReader io.Reader,
	groupsReader io.Reader,
	valuesReader io.Reader,
	translationsReader io.Reader,
) *CSVParseResult {
	result := &CSVParseResult{
		Data: &dto.ParsedCSV{},
	}

	result.Data.Items, result.Errors = p.parseItems(itemsReader, result.Errors)
	result.Data.Groups, result.Errors = p.parseGroups(groupsReader, result.Errors)
	result.Data.Values, result.Errors = p.parseValues(valuesReader, result.Errors)
	result.Data.Translations, result.Errors = p.parseTranslations(translationsReader, result.Errors)

	p.detectDuplicateHandles(result)

	return result
}

func (p *CSVParser) parseItems(r io.Reader, errors []dto.ValidationError) ([]dto.ItemRow, []dto.ValidationError) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, append(errors, dto.ValidationError{
			File:  "items.csv",
			Row:   0,
			Issue: "Failed to read CSV header",
		})
	}

	colMap := buildColumnMap(header)
	var items []dto.ItemRow
	rowNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		rowNum++
		if err != nil {
			errors = append(errors, dto.ValidationError{
				File:  "items.csv",
				Row:   rowNum,
				Issue: fmt.Sprintf("CSV parse error: %v", err),
			})
			continue
		}

		handle := getField(record, colMap, "handle")
		if strings.TrimSpace(handle) == "" {
			errors = append(errors, dto.ValidationError{
				File:  "items.csv",
				Row:   rowNum,
				Issue: "handle is required",
			})
			continue
		}

		categorySlug := getField(record, colMap, "category_slug")
		if strings.TrimSpace(categorySlug) == "" {
			errors = append(errors, dto.ValidationError{
				File:   "items.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "category_slug is required",
			})
		}

		priceBase, skip := parsePrice(getField(record, colMap, "price_base"), "items.csv", rowNum, handle, "price_base", &errors)
		if skip {
			continue
		}

		var priceCompareAt *float64
		compareAtStr := getField(record, colMap, "price_compare_at")
		if strings.TrimSpace(compareAtStr) != "" {
			val, err := strconv.ParseFloat(compareAtStr, 64)
			if err != nil {
				errors = append(errors, dto.ValidationError{
					File:   "items.csv",
					Row:    rowNum,
					Handle: handle,
					Issue:  "price_compare_at must be a valid number",
				})
			} else if val <= *priceBase {
				errors = append(errors, dto.ValidationError{
					File:   "items.csv",
					Row:    rowNum,
					Handle: handle,
					Issue:  "price_compare_at must be greater than price_base",
				})
			} else {
				priceCompareAt = &val
			}
		}

		isActive := parseBool(getField(record, colMap, "is_active"), "items.csv", rowNum, handle, "is_active", &errors)
		sortOrder := parseInt(getField(record, colMap, "sort_order"), "items.csv", rowNum, handle, "sort_order", true, &errors)
		imageURL := strings.TrimSpace(getField(record, colMap, "image_url"))

		items = append(items, dto.ItemRow{
			RowNumber:      rowNum,
			Handle:         handle,
			CategorySlug:   categorySlug,
			PriceBase:      *priceBase,
			PriceCompareAt: priceCompareAt,
			IsActive:       isActive,
			SortOrder:      sortOrder,
			ImageURL:       imageURL,
		})
	}

	return items, errors
}

func (p *CSVParser) parseGroups(r io.Reader, errors []dto.ValidationError) ([]dto.ModifierGroupRow, []dto.ValidationError) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, append(errors, dto.ValidationError{
			File:  "modifier_groups.csv",
			Row:   0,
			Issue: "Failed to read CSV header",
		})
	}

	colMap := buildColumnMap(header)
	var groups []dto.ModifierGroupRow
	rowNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		rowNum++
		if err != nil {
			errors = append(errors, dto.ValidationError{
				File:  "modifier_groups.csv",
				Row:   rowNum,
				Issue: fmt.Sprintf("CSV parse error: %v", err),
			})
			continue
		}

		handle := getField(record, colMap, "handle")
		if strings.TrimSpace(handle) == "" {
			errors = append(errors, dto.ValidationError{
				File:  "modifier_groups.csv",
				Row:   rowNum,
				Issue: "handle is required",
			})
			continue
		}

		itemHandle := getField(record, colMap, "item_handle")
		if strings.TrimSpace(itemHandle) == "" {
			errors = append(errors, dto.ValidationError{
				File:   "modifier_groups.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "item_handle is required",
			})
		}

		modifierType := strings.TrimSpace(getField(record, colMap, "modifier_type"))
		if modifierType != "Variant" && modifierType != "Option" {
			errors = append(errors, dto.ValidationError{
				File:   "modifier_groups.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "modifier_type must be 'Variant' or 'Option'",
			})
		}

		minSelect := parseInt(getField(record, colMap, "min_select"), "modifier_groups.csv", rowNum, handle, "min_select", true, &errors)

		var maxSelect *int
		maxStr := getField(record, colMap, "max_select")
		if strings.TrimSpace(maxStr) != "" {
			val := parseInt(maxStr, "modifier_groups.csv", rowNum, handle, "max_select", false, &errors)
			if val < minSelect {
				errors = append(errors, dto.ValidationError{
					File:   "modifier_groups.csv",
					Row:    rowNum,
					Handle: handle,
					Issue:  "max_select must be >= min_select",
				})
			}
			maxSelect = &val
		}

		sortOrder := parseInt(getField(record, colMap, "sort_order"), "modifier_groups.csv", rowNum, handle, "sort_order", true, &errors)

		groups = append(groups, dto.ModifierGroupRow{
			RowNumber:    rowNum,
			Handle:       handle,
			ItemHandle:   itemHandle,
			ModifierType: modifierType,
			MinSelect:    minSelect,
			MaxSelect:    maxSelect,
			SortOrder:    sortOrder,
		})
	}

	return groups, errors
}

func (p *CSVParser) parseValues(r io.Reader, errors []dto.ValidationError) ([]dto.ModifierValueRow, []dto.ValidationError) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, append(errors, dto.ValidationError{
			File:  "modifier_values.csv",
			Row:   0,
			Issue: "Failed to read CSV header",
		})
	}

	colMap := buildColumnMap(header)
	var values []dto.ModifierValueRow
	rowNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		rowNum++
		if err != nil {
			errors = append(errors, dto.ValidationError{
				File:  "modifier_values.csv",
				Row:   rowNum,
				Issue: fmt.Sprintf("CSV parse error: %v", err),
			})
			continue
		}

		handle := getField(record, colMap, "handle")
		if strings.TrimSpace(handle) == "" {
			errors = append(errors, dto.ValidationError{
				File:  "modifier_values.csv",
				Row:   rowNum,
				Issue: "handle is required",
			})
			continue
		}

		groupHandle := getField(record, colMap, "group_handle")
		if strings.TrimSpace(groupHandle) == "" {
			errors = append(errors, dto.ValidationError{
				File:   "modifier_values.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "group_handle is required",
			})
		}

		priceAdjStr := getField(record, colMap, "price_adjustment")
		priceAdj, err := strconv.ParseFloat(priceAdjStr, 64)
		if err != nil {
			errors = append(errors, dto.ValidationError{
				File:   "modifier_values.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "price_adjustment must be a valid number",
			})
			priceAdj = 0
		}

		isAvailable := parseBool(getField(record, colMap, "is_available"), "modifier_values.csv", rowNum, handle, "is_available", &errors)
		sortOrder := parseInt(getField(record, colMap, "sort_order"), "modifier_values.csv", rowNum, handle, "sort_order", true, &errors)

		values = append(values, dto.ModifierValueRow{
			RowNumber:       rowNum,
			Handle:          handle,
			GroupHandle:     groupHandle,
			PriceAdjustment: priceAdj,
			IsAvailable:     isAvailable,
			SortOrder:       sortOrder,
		})
	}

	return values, errors
}

func (p *CSVParser) parseTranslations(r io.Reader, errors []dto.ValidationError) ([]dto.TranslationRow, []dto.ValidationError) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, append(errors, dto.ValidationError{
			File:  "translations.csv",
			Row:   0,
			Issue: "Failed to read CSV header",
		})
	}

	colMap := buildColumnMap(header)
	var translations []dto.TranslationRow
	rowNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		rowNum++
		if err != nil {
			errors = append(errors, dto.ValidationError{
				File:  "translations.csv",
				Row:   rowNum,
				Issue: fmt.Sprintf("CSV parse error: %v", err),
			})
			continue
		}

		handle := getField(record, colMap, "handle")
		if strings.TrimSpace(handle) == "" {
			errors = append(errors, dto.ValidationError{
				File:  "translations.csv",
				Row:   rowNum,
				Issue: "handle is required",
			})
			continue
		}

		lang := strings.TrimSpace(getField(record, colMap, "lang"))
		if lang == "" {
			errors = append(errors, dto.ValidationError{
				File:   "translations.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "lang is required",
			})
		}

		name := strings.TrimSpace(getField(record, colMap, "name"))
		if name == "" {
			errors = append(errors, dto.ValidationError{
				File:   "translations.csv",
				Row:    rowNum,
				Handle: handle,
				Issue:  "name is required",
			})
		}

		description := strings.TrimSpace(getField(record, colMap, "description"))

		translations = append(translations, dto.TranslationRow{
			RowNumber:   rowNum,
			Handle:      handle,
			Lang:        lang,
			Name:        name,
			Description: description,
		})
	}

	return translations, errors
}

// detectDuplicateHandles finds handles that appear more than once in the same CSV.
func (p *CSVParser) detectDuplicateHandles(result *CSVParseResult) {
	seen := make(map[string]int)
	for _, item := range result.Data.Items {
		if prev, ok := seen[item.Handle]; ok {
			result.Errors = append(result.Errors, dto.ValidationError{
				File:   "items.csv",
				Row:    item.RowNumber,
				Handle: item.Handle,
				Issue:  fmt.Sprintf("duplicate handle (first seen at row %d)", prev),
			})
		} else {
			seen[item.Handle] = item.RowNumber
		}
	}

	seen = make(map[string]int)
	for _, g := range result.Data.Groups {
		if prev, ok := seen[g.Handle]; ok {
			result.Errors = append(result.Errors, dto.ValidationError{
				File:   "modifier_groups.csv",
				Row:    g.RowNumber,
				Handle: g.Handle,
				Issue:  fmt.Sprintf("duplicate handle (first seen at row %d)", prev),
			})
		} else {
			seen[g.Handle] = g.RowNumber
		}
	}

	seen = make(map[string]int)
	for _, v := range result.Data.Values {
		if prev, ok := seen[v.Handle]; ok {
			result.Errors = append(result.Errors, dto.ValidationError{
				File:   "modifier_values.csv",
				Row:    v.RowNumber,
				Handle: v.Handle,
				Issue:  fmt.Sprintf("duplicate handle (first seen at row %d)", prev),
			})
		} else {
			seen[v.Handle] = v.RowNumber
		}
	}
}

func buildColumnMap(header []string) map[string]int {
	m := make(map[string]int)
	for i, col := range header {
		m[strings.ToLower(strings.TrimSpace(col))] = i
	}
	return m
}

func getField(record []string, colMap map[string]int, colName string) string {
	if idx, ok := colMap[colName]; ok && idx < len(record) {
		return record[idx]
	}
	return ""
}

// parsePrice parses a price value, appending errors if invalid. Returns (value, skipRow).
func parsePrice(val, file string, row int, handle, field string, errors *[]dto.ValidationError) (*float64, bool) {
	str := strings.TrimSpace(val)
	if str == "" {
		*errors = append(*errors, dto.ValidationError{
			File:   file,
			Row:    row,
			Handle: handle,
			Issue:  fmt.Sprintf("%s is required", field),
		})
		return nil, true
	}
	f, err := strconv.ParseFloat(str, 64)
	if err != nil {
		*errors = append(*errors, dto.ValidationError{
			File:   file,
			Row:    row,
			Handle: handle,
			Issue:  fmt.Sprintf("%s must be a valid number", field),
		})
		return nil, true
	}
	if f < 0 {
		*errors = append(*errors, dto.ValidationError{
			File:   file,
			Row:    row,
			Handle: handle,
			Issue:  fmt.Sprintf("%s must be >= 0", field),
		})
	}
	return &f, false
}

func parseBool(val, file string, row int, handle, field string, errors *[]dto.ValidationError) bool {
	str := strings.ToLower(strings.TrimSpace(val))
	switch str {
	case "true", "1", "yes":
		return true
	case "false", "0", "no", "":
		return false
	default:
		*errors = append(*errors, dto.ValidationError{
			File:   file,
			Row:    row,
			Handle: handle,
			Issue:  fmt.Sprintf("%s must be true or false", field),
		})
		return false
	}
}

func parseInt(val, file string, row int, handle, field string, required bool, errors *[]dto.ValidationError) int {
	str := strings.TrimSpace(val)
	if str == "" {
		if required {
			*errors = append(*errors, dto.ValidationError{
				File:   file,
				Row:    row,
				Handle: handle,
				Issue:  fmt.Sprintf("%s is required", field),
			})
		}
		return 0
	}
	n, err := strconv.Atoi(str)
	if err != nil {
		*errors = append(*errors, dto.ValidationError{
			File:   file,
			Row:    row,
			Handle: handle,
			Issue:  fmt.Sprintf("%s must be a valid integer", field),
		})
		return 0
	}
	if n < 0 {
		*errors = append(*errors, dto.ValidationError{
			File:   file,
			Row:    row,
			Handle: handle,
			Issue:  fmt.Sprintf("%s must be >= 0", field),
		})
	}
	return n
}
