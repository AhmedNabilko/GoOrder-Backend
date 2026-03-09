# API Contracts: Categories Module

**Base URL**: `/api/v1`
**Auth**: JWT Bearer token (`Authorization: Bearer <access_token>`)
**Language**: Resolved from `?lang=` query param → `Accept-Language` header → user preference → `en`

---

## Endpoints Summary

| Method | Path | Auth | Role | Description |
|--------|------|------|------|-------------|
| `POST` | `/categories` | Required | Admin | Create a category with translations |
| `GET` | `/categories` | None | Any | List published categories |
| `GET` | `/categories/:id` | None | Any | Get a single category |
| `PUT` | `/categories/:id` | Required | Admin | Update a category and/or its translations |
| `DELETE` | `/categories/:id` | Required | Admin | Soft-delete (deactivate) a category |

---

## 1. Create Category

**`POST /api/v1/categories`**

Admin creates a new category. Translations are inline — one object per language. All supported languages (`en`, `ar`) are required.

### Request

**Headers**:
```
Authorization: Bearer <admin_access_token>
Content-Type: application/json
```

**Body**:
```json
{
  "parent_id": "550e8400-e29b-41d4-a716-446655440000",
  "image_url": "https://cdn.example.com/categories/beverages.png",
  "is_new": true,
  "is_coming_soon": false,
  "is_published": true,
  "sort_order": 1,
  "translations": [
    {
      "lang": "en",
      "name": "Beverages",
      "description": "Hot and cold drinks"
    },
    {
      "lang": "ar",
      "name": "مشروبات",
      "description": "مشروبات ساخنة وباردة"
    }
  ]
}
```

**How translations are stored** (EAV rows written to `category_translations`):
```
category_id | field       | lang | value
<new-uuid>  | name        | en   | Beverages
<new-uuid>  | name        | ar   | مشروبات
<new-uuid>  | description | en   | Hot and cold drinks
<new-uuid>  | description | ar   | مشروبات ساخنة وباردة
```

**Validation Rules**:
- `translations`: required; must include exactly one entry per supported language (`en` and `ar`)
- `translations[].name`: required, 1–200 chars, globally unique per language (case-insensitive)
- `translations[].description`: optional, max 1000 chars
- `parent_id`: optional; must be UUID of an existing non-deleted category; must not create a cycle
- `image_url`: optional; must be a valid URL
- `sort_order`: non-negative integer

### Response 201 Created
```json
{
  "success": true,
  "message": "Category created successfully",
  "data": {
    "id": "7b3e1234-abcd-4def-8901-abcdef012345",
    "parent_id": "550e8400-e29b-41d4-a716-446655440000",
    "image_url": "https://cdn.example.com/categories/beverages.png",
    "is_new": true,
    "is_coming_soon": false,
    "is_published": true,
    "sort_order": 1,
    "name": "Beverages",
    "description": "Hot and cold drinks",
    "created_at": "2026-03-09T10:00:00Z",
    "updated_at": "2026-03-09T10:00:00Z"
  }
}
```

> `name` and `description` in the response are resolved from the EAV rows for the request language.

### Error Responses

| Status | Code | Condition |
|--------|------|-----------|
| 400 | `validation.failed` | Missing/invalid fields |
| 400 | `category.missing_translations` | Not all supported languages provided |
| 400 | `category.unsupported_language` | Unknown `lang` value in translations |
| 409 | `category.name_conflict` | Name already exists for that language |
| 400 | `category.invalid_parent` | `parent_id` not found or deleted |
| 401 | `auth.unauthorized` | Missing or invalid token |
| 403 | `auth.forbidden` | Not an admin |

---

## 2. List Categories

**`GET /api/v1/categories`**

Returns published categories. No authentication required.

### Query Parameters

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `lang` | string | `en` | Language for name/description (`en` or `ar`) |
| `tree` | bool | `false` | If `true`, returns nested tree with children |
| `parent_id` | UUID | — | Filter to direct children of this parent |
| `page` | int | `1` | Page number (flat list only) |
| `limit` | int | `20` | Items per page, max 100 (flat list only) |
| `published` | string | — | Admin-only: `"all"` to include unpublished |

### Response 200 OK (flat list)
```json
{
  "success": true,
  "message": "Categories fetched successfully",
  "data": [
    {
      "id": "7b3e1234-abcd-4def-8901-abcdef012345",
      "parent_id": null,
      "image_url": "https://cdn.example.com/categories/beverages.png",
      "is_new": true,
      "is_coming_soon": false,
      "is_published": true,
      "sort_order": 1,
      "name": "Beverages",
      "description": "Hot and cold drinks",
      "created_at": "2026-03-09T10:00:00Z",
      "updated_at": "2026-03-09T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 42,
    "total_pages": 3
  }
}
```

### Response 200 OK (`?tree=true`)
```json
{
  "success": true,
  "message": "Categories fetched successfully",
  "data": [
    {
      "id": "...",
      "parent_id": null,
      "name": "Food",
      "is_published": true,
      "sort_order": 0,
      "children": [
        {
          "id": "...",
          "parent_id": "...",
          "name": "Beverages",
          "is_published": true,
          "sort_order": 1,
          "children": []
        }
      ]
    }
  ]
}
```

> No pagination meta when `?tree=true`.

---

## 3. Get Category by ID

**`GET /api/v1/categories/:id`**

Returns a single category with name/description resolved from EAV rows for the requested language.

### Query Parameters
- `lang` (string): `en` or `ar`

### Response 200 OK
```json
{
  "success": true,
  "message": "Categories fetched successfully",
  "data": {
    "id": "7b3e1234-abcd-4def-8901-abcdef012345",
    "parent_id": null,
    "image_url": "https://cdn.example.com/categories/beverages.png",
    "is_new": true,
    "is_coming_soon": false,
    "is_published": true,
    "sort_order": 1,
    "name": "Beverages",
    "description": "Hot and cold drinks",
    "created_at": "2026-03-09T10:00:00Z",
    "updated_at": "2026-03-09T10:00:00Z"
  }
}
```

### Error Responses
| Status | Code | Condition |
|--------|------|-----------|
| 404 | `category.not_found` | ID not found or soft-deleted |

---

## 4. Update Category

**`PUT /api/v1/categories/:id`**

Admin updates a category. All fields are optional (patch semantics). Only translation entries provided are upserted — omitting a language leaves its existing rows unchanged.

### Request Body (all fields optional)
```json
{
  "image_url": "https://cdn.example.com/new-image.png",
  "is_new": false,
  "is_coming_soon": true,
  "is_published": true,
  "sort_order": 2,
  "translations": [
    {
      "lang": "en",
      "name": "Drinks",
      "description": "All kinds of beverages"
    }
  ]
}
```

**How translations are upserted**: for each entry in `translations`, the service does `INSERT ... ON CONFLICT (category_id, field, lang) DO UPDATE SET value = excluded.value` for each field present (`name` always; `description` if provided).

### Response 200 OK
```json
{
  "success": true,
  "message": "Category updated successfully",
  "data": {
    "id": "7b3e1234-abcd-4def-8901-abcdef012345",
    "parent_id": null,
    "image_url": "https://cdn.example.com/new-image.png",
    "is_new": false,
    "is_coming_soon": true,
    "is_published": true,
    "sort_order": 2,
    "name": "Drinks",
    "description": "All kinds of beverages",
    "created_at": "2026-03-09T10:00:00Z",
    "updated_at": "2026-03-09T11:30:00Z"
  }
}
```

### Error Responses
| Status | Code | Condition |
|--------|------|-----------|
| 400 | `validation.failed` | Invalid field values |
| 404 | `category.not_found` | ID not found |
| 409 | `category.name_conflict` | Updated name conflicts with another category |
| 400 | `category.invalid_parent` | New `parent_id` not found |
| 400 | `category.circular_parent` | New `parent_id` creates a cycle |
| 401 | `auth.unauthorized` | Missing/invalid token |
| 403 | `auth.forbidden` | Not an admin |

---

## 5. Delete (Deactivate) Category

**`DELETE /api/v1/categories/:id`**

Soft-deletes a category. Category no longer appears in shop-facing list endpoints. Existing shop associations (future module) are unaffected.

### Response 200 OK
```json
{
  "success": true,
  "message": "Category deactivated successfully"
}
```

### Error Responses
| Status | Code | Condition |
|--------|------|-----------|
| 404 | `category.not_found` | ID not found or already deleted |
| 401 | `auth.unauthorized` | Missing/invalid token |
| 403 | `auth.forbidden` | Not an admin |

---

## i18n Translation Keys (category namespace)

Add to `internal/modules/i18n/locales/en.json` and `ar.json`:

| Key | English | Arabic |
|-----|---------|--------|
| `category.created` | Category created successfully | تم إنشاء الفئة بنجاح |
| `category.updated` | Category updated successfully | تم تحديث الفئة بنجاح |
| `category.deleted` | Category deactivated successfully | تم إلغاء تفعيل الفئة بنجاح |
| `category.fetched` | Categories fetched successfully | تم جلب الفئات بنجاح |
| `category.not_found` | Category not found | الفئة غير موجودة |
| `category.name_conflict` | A category with this name already exists | توجد فئة بهذا الاسم بالفعل |
| `category.invalid_parent` | Parent category not found or invalid | الفئة الأم غير موجودة أو غير صالحة |
| `category.circular_parent` | A category cannot be its own ancestor | لا يمكن أن تكون الفئة سلفًا لنفسها |
| `category.missing_translations` | Translations for all supported languages are required | مطلوب ترجمات لجميع اللغات المدعومة |
| `category.unsupported_language` | Unsupported language code | كود اللغة غير مدعوم |
