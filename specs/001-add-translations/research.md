# Research: Backend Translations (i18n)

**Feature**: `001-add-translations`  
**Date**: 2026-03-04  
**Status**: Complete — no NEEDS CLARIFICATION items remain

---

## Decision 1: In-Memory Translation Cache Architecture

**Decision**: Use a `sync.RWMutex`-protected `map[string]map[string]string` (key → lang → value) loaded at startup from the database and refreshed by a background goroutine every 60 seconds.

**Rationale**: Language resolution happens on every single request. A DB round-trip per request would violate SC-002 (< 50ms overhead). An in-memory map with read-write mutex gives O(1) lookup with minimal lock contention — reads are concurrent and writes (reload) happen only once per 60 seconds. This matches how the existing JWT manager works (loaded once at startup, reused across requests).

**Alternatives considered**:
- Redis cache for translations: rejected — adds infra dependency for a problem stdlib solves. Redis is already used for OAuth state; reusing it here would couple unrelated concerns.
- Per-request DB lookup with GORM: rejected — violates latency constraint (SC-002) and FR-012.
- File-based JSON only (no DB): rejected — SC-004 requires admin edits to be live without restart, which requires DB as the authoritative source.

**Implementation notes**:
- `internal/pkg/i18n/i18n.go` owns the `Translator` struct and the `sync.RWMutex`.
- `LoadTranslations(db)` is called once at startup (in `main.go` after DB connect).
- `StartBackgroundReload(ctx, db, 60*time.Second)` launches a goroutine; context cancellation stops it on graceful shutdown.
- `T(lang, key)` acquires a read lock, looks up the key, returns the value or falls back to `en`, then falls back to the key itself.

---

## Decision 2: Language Resolution Priority Chain

**Decision**: `?lang=` query param → `Accept-Language` header (primary tag only) → authenticated user's saved preference (DB lookup, cached in request context) → default `en`.

**Rationale**: This is the industry-standard resolution order used by frameworks like Django i18n and Spring LocaleResolver. It allows developers/clients to force a language for testing, respects browser preferences for anonymous users, and rewards authenticated users with automatic persistence.

**Alternatives considered**:
- Cookie-based resolution for guests: rejected in clarification session (Q2). Adds session management complexity with no meaningful benefit — `?lang=` serves the same purpose stateless.
- Subdomain/path-based resolution (`/ar/...`): not applicable — this is an API backend, not a rendered web app.

**Implementation notes**:
- `internal/middleware/i18n.go` implements `I18nMiddleware(jwtManager, preferenceRepo)`.
- The resolved language string is stored in `c.Locals("lang")` (type `string`, value `"en"` or `"ar"`).
- `Accept-Language` parsing: extract the first language tag before `-` or `,`. Unsupported codes fall through to next priority level.
- The preference DB lookup only runs if: no `?lang=` param, no valid `Accept-Language`, and the user is authenticated (`c.Locals("userID")` is set). This avoids unnecessary DB hits for unauthenticated requests.

---

## Decision 3: Polymorphic Entity Translation Table

**Decision**: A single `entity_translations` table with columns `(entity_id UUID, entity_type VARCHAR, field VARCHAR, lang VARCHAR, value TEXT)` and a unique index on `(entity_id, entity_type, field, lang)`.

**Rationale**: Store and product modules (Sprint 5+) need bilingual `name` and `description`. A polymorphic table:
- Requires a single migration now and no schema change when new entity types are added.
- Keeps translated values as plain TEXT columns — fully indexable with `CREATE INDEX` on `(entity_type, field, lang, value)` for filter/sort queries (SC-005).
- Decouples the i18n concern from the store/product schema — those modules don't need to carry language-specific columns.

**Alternatives considered**:
- Per-entity translation tables (`store_translations`, `product_translations`): rejected — requires a new migration per entity type; identical structure repeated N times.
- Separate columns per language (`name_en`, `name_ar`): rejected in clarification session (Q3). Breaks down with query flexibility — you can't easily do `WHERE name = ?` in a language-agnostic way, and adding a third language requires a schema migration.
- JSONB column on the entity: rejected (raised by user in clarification). JSONB requires `->>`/`@>` operators for querying; cannot use standard B-tree indexes on values; full-text search requires GIN indexes with explicit `jsonb_to_tsvector`.

**Implementation notes**:
- Table name: `entity_translations`.
- Unique constraint: `(entity_id, entity_type, field, lang)` — enforced at DB level, GORM `OnConflict` upsert on write.
- The `internal/pkg/i18n/helpers.go` exposes `GetEntityTranslation(db, lang, entityID, entityType, field string)` — a simple GORM call. No caching: entity content is user-generated, too large and volatile to cache in the static translation map.
- Fallback logic: if no record for `lang=ar`, query again for `lang=en`. If neither exists, return `""`.

---

## Decision 4: Updating `responses` and `validators` for i18n

**Decision**: Thread the resolved language (`lang string`) through `responses.Error`, `responses.ValidationError`, and `validators.ValidateRequest` by reading it from `fiber.Ctx.Locals("lang")` — no signature changes to existing helpers.

**Rationale**: Changing function signatures would break every existing call site. Instead, the language is read directly from `c.Locals("lang")` inside handlers, or new i18n-aware wrapper functions are added alongside existing ones. The key principle: **existing callers are unaffected**; new handlers use the i18n-aware path.

**Alternatives considered**:
- Change all `responses.*` signatures to accept `lang string`: breaking change to every existing handler. Rejected — Constitution VII (simplicity) and risk of regressions.
- Inject `Translator` into every handler: over-engineered. The Translator is a package-level singleton (package `i18n`), accessible anywhere without injection.

**Implementation notes**:
- `internal/pkg/i18n/i18n.go` exposes a package-level `Default *Translator` initialized in `main.go`.
- New helper: `responses.I18nError(c, appErr, lang)` — translates `appErr.Message` via `i18n.Default.T(lang, appErr.Code)` before serializing.
- `validators.ValidateRequest` is updated to accept an optional `lang` parameter via a new `ValidateRequestI18n(c, data, lang)` function. The original `ValidateRequest` is preserved unchanged.
- All validation error messages in `getErrorMessage` are mapped to translation keys (e.g., `validation.required`, `validation.email`) and looked up via `i18n.Default.T(lang, key)`.

---

## Decision 5: Static Translation Keys (Baseline Set)

**Decision**: Seed the `translations` table from `internal/modules/i18n/locales/en.json` and `ar.json` at application startup (if not already present — upsert by key).

**Rationale**: Keeps the baseline bilingual content version-controlled in JSON files (auditable via git), while still allowing admins to override individual keys at runtime via the admin API. The JSON files act as the "factory defaults" and are applied idempotently on every startup.

**Key namespace structure** (dot-notation):
```
auth.*          — authentication errors (auth.invalid_credentials, auth.token_expired, ...)
validation.*    — field validation messages (validation.required, validation.email, ...)
error.*         — generic HTTP errors (error.not_found, error.forbidden, ...)
notification.*  — push/email notification templates (future)
general.*       — common UI strings (general.success, general.updated, ...)
```

**Alternatives considered**:
- Migration-only seed (SQL INSERT in goose file): rejected — translation content would not be git-diffable in a human-readable format, and updates would require new migrations.
- No seeding — admin must populate manually: rejected — SC-001 requires 100% of baseline messages to be translated on day one.

---

## Decision 6: `user_preferences` Table vs. `language` Column on `users`

**Decision**: Create a separate `user_preferences` table (one-to-one with `users`) rather than adding a `language` column to `users`.

**Rationale**: The `users` table already has a `language VARCHAR(10) DEFAULT 'en'` column. However, user preferences will grow (timezone, currency, notification settings) and embedding them all in `users` bloats the core identity table. The spec defines `UserPreference` as a distinct entity. A separate table is cleaner and matches the sprint plan's `user_preferences` table definition exactly.

**Migration strategy**: The existing `users.language` column is kept as-is (it is already used in `PublicUser` response). The new `user_preferences` table is the authoritative source for the language preference going forward. The middleware reads from `user_preferences` first; the `users.language` column is not removed (backward compatible).

**Alternatives considered**:
- Reuse `users.language` column directly: would require `ALTER TABLE users ADD COLUMN timezone ...` later, coupling all preference concerns to the users migration chain. Rejected.
- Store preferences in Redis only: no persistence guarantee. Rejected.
