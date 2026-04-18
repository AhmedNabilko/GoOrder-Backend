# Swagger Annotation Guide

> **This file is a Claude Code skill** — it is loaded as instructions when working on Swagger docs.
> **Do not modify this file** unless the project conventions genuinely change. It is the single source of truth for annotation rules.

Quick reference for writing consistent godoc annotations in GoOrder handlers.

## Regenerate docs

```bash
swag init -g cmd/api/main.go --output docs --parseDependency --parseInternal
```

Always hard-refresh Swagger UI (Ctrl+Shift+R) after regenerating.

## Annotation template

```go
// FunctionName godoc
// @Summary      Short action title
// @Description  Full description. Mention defaults, filters, pagination limits, etc.
// @ID           kebab-case-unique-id
// @Tags         <tag-name>
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Resource UUID"
// @Param        request body dto.SomeRequest true "Request payload"
// @Success      200 {object} responses.Response{data=dto.SomeResponse} "Success message"
// @Failure      400 {object} responses.Response "Bad request"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/resource/{id} [get]
```

## Approved tags (in display order)

| Tag | Used for |
|-----|----------|
| `system` | Health checks, API metadata |
| `auth` | Register, login, logout, tokens, password |
| `oauth` | Google/Facebook OAuth2 flows |
| `users` | Profile, addresses, preferences |
| `admin` | User management, driver management, platform ops |
| `stores` | Public store browsing |
| `stores-owner` | Owner: manage own store |
| `stores-admin` | Admin: approve/reject/suspend stores |
| `categories` | Store categories |
| `cities` | City management, delivery zones |
| `menu-items` | Menu, options, images, translations |
| `driver` | Driver registration and profile |
| `translations` | i18n key management |
| `promotions-admin` | Admin: create/manage platform-wide campaigns |
| `promotions-owner` | Store owner: manage own store campaigns |
| `promotions-public` | Public: browse active campaigns, validate promo codes |
| `updates` | Public mobile app update status checks |
| `updates-admin` | Admin update configuration management |

Tag display order is controlled by `// @tag.name` declarations at the top of `cmd/api/main.go`. Add new tags there in the right position before using them.

## Demo data

### JSON body endpoints
Add `example:` struct tags to DTO fields — Swagger UI renders them as a pre-filled JSON block:

```go
type CreateFooRequest struct {
    Name string `json:"name" validate:"required" example:"My Store"`
    Age  int    `json:"age"  validate:"required" example:"25"`
}
```

### FormData / header params
Use `default(value)` in `@Param` — this actually pre-fills the input box.
**Do NOT use `example(value)`** — in Swagger 2.0 that only shows as a hint label, the field stays empty.

```go
// @Param  Accept-Language header  string false "Preferred language" default(en)
// @Param  first_name      formData string false "First name"        default(Ahmed)
// @Param  gender          formData string false "Gender"            Enums(male,female,other) default(male)
// @Param  avatar          formData file   false "Avatar image"
```

### Query params
Add `example:` struct tags on the DTO query struct fields (same as JSON body).

## Streaming / non-JSON responses

For endpoints that return a file (CSV, binary, etc.) use `@Produce` for the content type and `{string}` for the response body:

```go
// @Produce      text/csv
// @Success      200 {string} string "CSV file"
```

## Pagination responses

```go
// @Success 200 {object} responses.Response{data=[]dto.ItemResponse} "..."
```

With meta:

```go
// @Success 200 {object} responses.ResponseWithMeta{data=[]dto.ItemResponse} "..."
```

## Catalog Import Endpoints

### Download Templates

```go
// DownloadTemplates godoc
// @Summary      Download catalog import templates
// @Description  Downloads CSV templates for importing store catalog (products, options, variations). Templates include required headers and sample data.
// @ID           download-catalog-templates
// @Tags         admin
// @Produce      text/csv
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Success      200 {string} string "CSV file"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/stores/catalog/import/templates [get]
```

### Import Catalog

```go
// Import godoc
// @Summary      Import store catalog from CSV
// @Description  Imports products, options, and variations from a CSV file. The file must contain required headers matching the template. Supports partial imports - existing items are updated, new items are created.
// @ID           import-store-catalog
// @Tags         admin
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        store_id path string true "Store UUID"
// @Param        file formData file true "CSV file with catalog data"
// @Success      200 {object} responses.Response{data=dto.ImportResultResponse} "Catalog imported successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid file format or data"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      404 {object} responses.Response "Store not found"
// @Failure      422 {object} responses.Response "Validation error - missing required columns"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/stores/{store_id}/catalog/import [post]
```
