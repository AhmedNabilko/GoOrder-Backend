# Swagger Annotation Guide

> **This file is a Claude Code skill** — it is loaded as instructions when working on Swagger docs.
> **Do not modify this file** unless the project conventions genuinely change. It is the single source of truth for annotation rules.

Quick reference for writing consistent godoc annotations in GoOrder handlers.

## Regenerate docs

```bash
swag init -g cmd/api/main.go --output docs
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
