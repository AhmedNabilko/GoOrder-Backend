// Package i18n provides a lightweight, in-memory translation engine backed by
// a PostgreSQL translations table. It supports English ("en") and Arabic ("ar")
// with automatic English fallback when a translation key or language is missing.
package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

// translationRow is a minimal struct used only for loading rows from the DB.
type translationRow struct {
	Key string
	En  string
	Ar  string
}

// Translator is a thread-safe, in-memory store of translation strings.
// The data map layout is: key → { "en": "...", "ar": "..." }
type Translator struct {
	mu   sync.RWMutex
	data map[string]map[string]string
	db   *gorm.DB
}

// Default is the package-level singleton set by Init. All helpers (T, etc.)
// operate on this instance so callers never need to thread the Translator through
// their call stacks.
var Default *Translator

// Init loads all non-deleted Translation rows into the in-memory cache and sets
// the package-level Default singleton. It must be called once after the database
// connection is established and before routes are served.
func Init(db *gorm.DB) error {
	t := &Translator{db: db}
	if err := t.load(); err != nil {
		return fmt.Errorf("i18n: failed to load translations: %w", err)
	}
	Default = t
	return nil
}

// InitFromFiles initializes the package-level translator directly from locale
// files (en.json and ar.json). This is useful in tests that need deterministic
// i18n behavior without requiring a live database.
func InitFromFiles(localesDir string) error {
	enData, err := readJSONFile(strings.TrimRight(localesDir, "/\\") + "/en.json")
	if err != nil {
		return fmt.Errorf("i18n: reading en.json: %w", err)
	}
	arData, err := readJSONFile(strings.TrimRight(localesDir, "/\\") + "/ar.json")
	if err != nil {
		return fmt.Errorf("i18n: reading ar.json: %w", err)
	}

	keys := make(map[string]struct{}, len(enData)+len(arData))
	for k := range enData {
		keys[k] = struct{}{}
	}
	for k := range arData {
		keys[k] = struct{}{}
	}

	data := make(map[string]map[string]string, len(keys))
	for k := range keys {
		data[k] = map[string]string{
			"en": enData[k],
			"ar": arData[k],
		}
	}

	Default = &Translator{data: data}
	return nil
}

// load fetches all rows from the translations table and replaces the in-memory
// map atomically under a write lock.
func (t *Translator) load() error {
	if t.db == nil {
		return fmt.Errorf("i18n: database connection is nil")
	}
	var rows []translationRow
	if err := t.db.
		Table("translations").
		Select("key, en, ar").
		Where("deleted_at IS NULL").
		Find(&rows).Error; err != nil {
		return err
	}

	data := make(map[string]map[string]string, len(rows))
	for _, r := range rows {
		data[r.Key] = map[string]string{
			"en": r.En,
			"ar": r.Ar,
		}
	}

	t.mu.Lock()
	t.data = data
	t.mu.Unlock()

	logger.Info(fmt.Sprintf("Translation cache loaded: %d keys", len(rows)))
	return nil
}

// T returns the translated string for the given language and key.
// Resolution order:
//  1. data[key][lang]   — exact match
//  2. data[key]["en"]   — English fallback
//  3. key               — raw key fallback (never panics, never errors)
func T(lang, key string) string {
	if Default == nil {
		return key
	}
	return Default.T(lang, key)
}

// T is the instance-level translation lookup.
func (t *Translator) T(lang, key string) string {
	t.mu.RLock()
	langs, ok := t.data[key]
	t.mu.RUnlock()

	if !ok {
		return key
	}
	if v, found := langs[lang]; found && v != "" {
		return v
	}
	if v, found := langs["en"]; found && v != "" {
		return v
	}
	return key
}

// StartBackgroundReload starts a goroutine that calls load() every interval.
// It stops cleanly when ctx is cancelled (e.g. during graceful shutdown).
func StartBackgroundReload(ctx context.Context, db *gorm.DB, interval time.Duration) {
	if Default == nil {
		// Safety: if Init was never called, create a bare translator so the
		// goroutine has something to reload into.
		Default = &Translator{db: db}
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		logger.Info(fmt.Sprintf("Translation cache background reload started, interval=%s", interval))
		for {
			select {
			case <-ctx.Done():
				logger.Info("Translation cache background reload stopped")
				return
			case <-ticker.C:
				if err := Default.load(); err != nil {
					logger.Error(err, "Translation cache reload failed")
				} else {
					logger.Info("Translation cache reloaded")
				}
			}
		}
	}()
}

// SeedTranslations reads en.json and ar.json from localesDir and upserts each
// key into the translations table. Existing rows are updated (en, ar values
// overwritten); new rows are inserted. This keeps the DB in sync with the
// version-controlled JSON files on every startup.
func SeedTranslations(db *gorm.DB, localesDir string) error {
	enData, err := readJSONFile(localesDir + "/en.json")
	if err != nil {
		return fmt.Errorf("i18n: reading en.json: %w", err)
	}
	arData, err := readJSONFile(localesDir + "/ar.json")
	if err != nil {
		return fmt.Errorf("i18n: reading ar.json: %w", err)
	}

	type upsertRow struct {
		Key      string
		En       string
		Ar       string
		Category string
	}

	rows := make([]upsertRow, 0, len(enData))
	for key, enVal := range enData {
		arVal := arData[key]
		category := categoryFromKey(key)
		rows = append(rows, upsertRow{Key: key, En: enVal, Ar: arVal, Category: category})
	}

	for _, row := range rows {
		sql := `
			INSERT INTO translations (id, key, en, ar, category, created_at, updated_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, NOW(), NOW())
			ON CONFLICT (key) DO UPDATE SET en = EXCLUDED.en, ar = EXCLUDED.ar, updated_at = NOW()
		`
		if err := db.Exec(sql, row.Key, row.En, row.Ar, row.Category).Error; err != nil {
			return fmt.Errorf("i18n: upserting key %q: %w", row.Key, err)
		}
	}

	logger.Info(fmt.Sprintf("Translation seed completed: %d keys", len(rows)))
	return nil
}

// readJSONFile reads a JSON file and returns it as a map[string]string.
func readJSONFile(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// categoryFromKey infers the translation category from the key prefix.
func categoryFromKey(key string) string {
	for i := 0; i < len(key); i++ {
		if key[i] == '.' {
			prefix := key[:i]
			switch prefix {
			case "auth":
				return "auth"
			case "validation":
				return "validation"
			case "error":
				return "error"
			case "general":
				return "general"
			case "notification":
				return "notification"
			}
			return "general"
		}
	}
	return "general"
}
