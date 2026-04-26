package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/modules/catalogimport/dto"
)

// CategoryLookup is an interface for checking if a category slug exists and resolving it to an ID.
type CategoryLookup interface {
	SlugExists(ctx context.Context, slug string) (bool, error)
	GetIDBySlug(ctx context.Context, slug string) (uuid.UUID, error)
}

// Validator performs relational validation across all parsed CSV data.
type Validator struct {
	categoryLookup CategoryLookup
}

// NewValidator creates a new Validator.
func NewValidator(categoryLookup CategoryLookup) *Validator {
	return &Validator{categoryLookup: categoryLookup}
}

// Validate performs all relational validations on the parsed CSV data.
// It collects all errors before returning (never fail-fast).
func (v *Validator) Validate(ctx context.Context, data *dto.ParsedCSV) []dto.ValidationError {
	var errors []dto.ValidationError

	// Build handle sets for cross-reference checks
	itemHandles := make(map[string]bool)
	for _, item := range data.Items {
		itemHandles[item.Handle] = true
	}

	groupHandles := make(map[string]bool)
	for _, g := range data.Groups {
		groupHandles[g.Handle] = true
	}

	valueHandles := make(map[string]bool)
	for _, v := range data.Values {
		valueHandles[v.Handle] = true
	}

	// Build a set of all handles that need English translations
	allHandles := make(map[string]bool)
	for h := range itemHandles {
		allHandles[h] = true
	}
	for h := range groupHandles {
		allHandles[h] = true
	}
	for h := range valueHandles {
		allHandles[h] = true
	}

	// Validate category_slug existence (concurrent lookups)
	errors = append(errors, v.validateCategorySlugs(ctx, data.Items)...)

	// Validate group.item_handle references items.csv
	for _, g := range data.Groups {
		if g.ItemHandle != "" && !itemHandles[g.ItemHandle] {
			errors = append(errors, dto.ValidationError{
				File:   "modifier_groups.csv",
				Row:    g.RowNumber,
				Handle: g.Handle,
				Issue:  fmt.Sprintf("item_handle '%s' not found in items.csv", g.ItemHandle),
			})
		}
	}

	// Validate value.group_handle references modifier_groups.csv
	for _, val := range data.Values {
		if val.GroupHandle != "" && !groupHandles[val.GroupHandle] {
			errors = append(errors, dto.ValidationError{
				File:   "modifier_values.csv",
				Row:    val.RowNumber,
				Handle: val.Handle,
				Issue:  fmt.Sprintf("group_handle '%s' not found in modifier_groups.csv", val.GroupHandle),
			})
		}
	}

	// Validate translation handles reference items, groups, or values
	for _, t := range data.Translations {
		_, isItem := itemHandles[t.Handle]
		_, isGroup := groupHandles[t.Handle]
		_, isValue := valueHandles[t.Handle]
		if !isItem && !isGroup && !isValue {
			errors = append(errors, dto.ValidationError{
				File:   "translations.csv",
				Row:    t.RowNumber,
				Handle: t.Handle,
				Issue:  fmt.Sprintf("handle '%s' not found in items, modifier_groups, or modifier_values", t.Handle),
			})
		}
	}

	// Validate English translation required for every handle
	errors = append(errors, v.validateEnglishTranslations(data, allHandles)...)

	return errors
}

// validateCategorySlugs checks that all category_slug values exist in the database.
func (v *Validator) validateCategorySlugs(ctx context.Context, items []dto.ItemRow) []dto.ValidationError {
	var errors []dto.ValidationError
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Collect unique slugs
	slugSet := make(map[string][]int) // slug -> row numbers
	for _, item := range items {
		if item.CategorySlug != "" {
			slugSet[item.CategorySlug] = append(slugSet[item.CategorySlug], item.RowNumber)
		}
	}

	type slugResult struct {
		slug    string
		exists  bool
		err     error
		rowNums []int
	}

	results := make(chan slugResult, len(slugSet))

	for slug, rowNums := range slugSet {
		wg.Add(1)
		go func(slug string, rowNums []int) {
			defer wg.Done()
			exists, err := v.categoryLookup.SlugExists(ctx, slug)
			results <- slugResult{slug: slug, exists: exists, err: err, rowNums: rowNums}
		}(slug, rowNums)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		if res.err != nil {
			mu.Lock()
			for _, row := range res.rowNums {
				errors = append(errors, dto.ValidationError{
					File:  "items.csv",
					Row:   row,
					Issue: fmt.Sprintf("error checking category_slug '%s': %v", res.slug, res.err),
				})
			}
			mu.Unlock()
			continue
		}
		if !res.exists {
			mu.Lock()
			for _, row := range res.rowNums {
				errors = append(errors, dto.ValidationError{
					File:  "items.csv",
					Row:   row,
					Issue: fmt.Sprintf("category_slug '%s' does not exist", res.slug),
				})
			}
			mu.Unlock()
		}
	}

	return errors
}

// validateEnglishTranslations ensures every handle has at least one en translation.
func (v *Validator) validateEnglishTranslations(data *dto.ParsedCSV, allHandles map[string]bool) []dto.ValidationError {
	var errors []dto.ValidationError

	// Build set of handles that have en translations
	hasEnTranslation := make(map[string]bool)
	for _, t := range data.Translations {
		if t.Lang == "en" {
			hasEnTranslation[t.Handle] = true
		}
	}

	for handle := range allHandles {
		if !hasEnTranslation[handle] {
			errors = append(errors, dto.ValidationError{
				File:   "translations.csv",
				Row:    0,
				Handle: handle,
				Issue:  "missing required English translation",
			})
		}
	}

	return errors
}
