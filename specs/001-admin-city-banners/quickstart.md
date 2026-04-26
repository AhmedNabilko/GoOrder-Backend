# Quickstart: Admin City Banners

## Objective

Implement and verify admin-managed city banners with localized API messages, swagger examples, and image upload in the same create/update endpoint.

## 1) Implementation Steps

1. Create new module structure:
   - `internal/modules/banners/dto`
   - `internal/modules/banners/models`
   - `internal/modules/banners/repository`
   - `internal/modules/banners/service`
   - `internal/modules/banners/handlers`
2. Add banner model and repository operations for CRUD + city/status list queries.
3. Add service rules:
   - admin-only management behavior
   - city existence validation
   - at-least-one-of (`image` or `heading`) validation
   - optional display order handling
   - active/inactive lifecycle handling
   - image upload/delete through existing Bunny workflow
4. Add handler endpoints:
   - admin: create/list/get/update/delete
   - public/client: list active banners by city
5. Register routes under `/api/v1` with auth/RBAC middleware for admin endpoints.
6. Add i18n keys/messages in both `en` and `ar` locale files.
7. Add swagger annotations for every endpoint with request/response examples.

## 2) Validation Checklist

- Create banner accepts multipart form-data with file + fields in one request.
- Non-admin management access returns localized forbidden/unauthorized messages.
- Missing both image and heading fails with localized validation message.
- City endpoint returns active banners only, carousel-ready list.
- Swagger shows all endpoints with valid examples.

### API Documentation Verification Notes (US3)

- `POST /api/v1/admin/banners` appears in Swagger with multipart request fields (`city_id`, `image`, `action`, `heading`, `description`, `overlay_color`, `display_order`, `is_active`) and success/error responses (201/400/401/403/404/500).
- `GET /api/v1/admin/banners` appears with query filters (`city_id`, `is_active`, `page`, `limit`) and responses (200/400/401/403/500).
- `GET /api/v1/admin/banners/{id}` appears with path/header parameters and responses (200/400/401/403/404/500).
- `PUT /api/v1/admin/banners/{id}` appears with multipart update fields (including `image_url` override/clear support) and responses (200/400/401/403/404/500).
- `DELETE /api/v1/admin/banners/{id}` appears with path/header parameters and responses (200/400/401/403/404/500).
- `GET /api/v1/cities/{city_id}/banners` appears as public endpoint with responses (200/400/404/500).
- Examples are present for UUIDs, action deep links, overlay colors, and banner text fields.
- Manual translation checks: with `Accept-Language: en` and `Accept-Language: ar`, verify success and error messages are returned in the requested language for at least one success flow and one failure flow.

## 3) Suggested Test Commands

```bash
go test -v ./internal/modules/banners/...
go test -v ./...
```

## 4) Manual API Smoke Flow

1. `POST /api/v1/admin/banners` with admin token and multipart payload.
2. `GET /api/v1/admin/banners?city_id=<id>` verify created record.
3. `PUT /api/v1/admin/banners/{id}` update optional fields and/or image.
4. `PUT /api/v1/admin/banners/{id}` set `is_active=false`.
5. `GET /api/v1/cities/{city_id}/banners` verify inactive banner hidden.
6. `DELETE /api/v1/admin/banners/{id}` verify removal.

### Localized Banner Content Smoke Scenarios (Phase 7)

1. Create banner with `translations` containing both `en` and `ar` entries:
   - `heading`, `description`, and `cta_action_text` in both languages.
2. `GET /api/v1/admin/banners/{id}` with `Accept-Language: en`:
   - verify English `heading`, `description`, and `cta_action_text` are returned.
3. `GET /api/v1/admin/banners/{id}` with `Accept-Language: ar`:
   - verify Arabic `heading`, `description`, and `cta_action_text` are returned.
4. Update the same banner with partial `translations` payload (e.g., update only Arabic CTA):
   - verify patched localized field is reflected.
5. Fallback check:
   - remove/omit Arabic value for one field (e.g., `cta_action_text`), then request `Accept-Language: ar`.
   - verify fallback to English value for the missing Arabic field.
6. Public endpoint check:
   - `GET /api/v1/cities/{city_id}/banners` with `Accept-Language: en` and `ar`.
   - verify active-only banners and localized `heading`/`description`/`cta_action_text` in each language.

### Phase 6 Manual Validation Notes

- 2026-04-19: Automated verification completed.
- `go test -v ./internal/modules/banners/...`: PASS.
- `go test -v ./...`: PASS (full regression).
- No implementation deltas identified during this validation run.

### Phase 7 Validation Notes

- 2026-04-19: Automated validation completed after multi-language + CTA localization updates.
- `go test -v ./internal/modules/banners/...`: PASS.
- `go test -v ./...`: PASS (full regression).
- Translation parse errors now return localized key `banner.invalid_translations_json`.
- Translation coverage validation uses localized key `banner.translation_required`.
- No implementation deltas identified from automated validation.

## 5) Done Criteria

- Feature aligns with `spec.md` requirements FR-001..FR-016.
- Swagger docs are generated and include banner endpoints with examples.
- All user-facing API messages for banner flows are translated in English and Arabic.
