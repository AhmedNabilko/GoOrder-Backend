# API Contract: Download Import Templates

## Endpoint

**GET** `/api/v1/admin/catalog/import/templates`

## Authentication

Required: Bearer token in Authorization header

```
Authorization: Bearer <jwt_token>
```

## Authorization

User must have `admin` role.

## Request

No request body or query parameters.

### Request Example

```http
GET /api/v1/admin/catalog/import/templates HTTP/1.1
Host: api.goorder.com
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

## Response

### Success Response (200 OK)

**Headers**:
| Header | Value |
|--------|-------|
| Content-Type | `application/zip` |
| Content-Disposition | `attachment; filename="catalog_import_templates.zip"` |

**Body**: Binary ZIP file containing:
- `items_template.csv`
- `modifier_groups_template.csv`
- `modifier_values_template.csv`
- `translations_template.csv`

### Error Responses

#### 401 Unauthorized

User not authenticated or token invalid.

```json
{
  "success": false,
  "error": {
    "code": "auth.token_invalid",
    "message": "Invalid token"
  }
}
```

#### 403 Forbidden

User authenticated but lacks admin role.

```json
{
  "success": false,
  "error": {
    "code": "auth.insufficient_permissions",
    "message": "Insufficient permissions"
  }
}
```

#### 429 Too Many Requests

User exceeded rate limit (10 downloads per hour).

```json
{
  "success": false,
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests. Please try again later."
  }
}
```

## Rate Limiting

- **Limit**: 10 requests per user per hour
- **Key**: User ID (from JWT token)
- **Window**: Fixed 1-hour windows
- **Reset**: Automatic when window expires

## Side Effects

- All download attempts (success and failure) are logged with user ID, timestamp, status, and IP address

## OpenAPI/Swagger Summary

```yaml
get:
  summary: Download import templates
  description: Download a ZIP archive containing CSV templates for catalog bulk import
  tags: [catalog-import]
  security:
    - BearerAuth: []
  responses:
    '200':
      description: ZIP file download
      headers:
        Content-Type:
          schema:
            type: string
            example: application/zip
        Content-Disposition:
          schema:
            type: string
            example: "attachment; filename=\"catalog_import_templates.zip\""
      content:
        application/zip:
          schema:
            type: string
            format: binary
    '401':
      description: Unauthorized - invalid or missing token
    '403':
      description: Forbidden - admin role required
    '429':
      description: Too many requests - rate limit exceeded
```
