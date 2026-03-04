package i18n

import (
	"gorm.io/gorm"
)

// GetEntityTranslation queries the entity_translations table for the translated
// value of a specific field belonging to an entity (e.g. a store name in Arabic).
//
// Behaviors:
//
//	(a) Happy path — returns the value for the requested language when a matching
//	    record exists (entity_id + entity_type + field + lang).
//
//	(b) Language fallback — if no record exists for the requested lang, retries
//	    the query with lang="en". Returns the English value if found.
//
//	(c) Empty fallback — returns "" when no record exists for either the requested
//	    language or English. Callers may treat "" as "use the entity's own field".
func GetEntityTranslation(db *gorm.DB, lang, entityID, entityType, field string) string {
	value := queryEntityTranslation(db, entityID, entityType, field, lang)
	if value != "" {
		return value
	}
	if lang != "en" {
		value = queryEntityTranslation(db, entityID, entityType, field, "en")
	}
	return value
}

// queryEntityTranslation performs a single SELECT against entity_translations.
// Returns the value string or "" if no matching row is found.
func queryEntityTranslation(db *gorm.DB, entityID, entityType, field, lang string) string {
	var value string
	db.Table("entity_translations").
		Select("value").
		Where("entity_id = ? AND entity_type = ? AND field = ? AND lang = ? AND deleted_at IS NULL",
			entityID, entityType, field, lang).
		Limit(1).
		Scan(&value)
	return value
}
