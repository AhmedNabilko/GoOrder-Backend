# Update Configuration API

Manage update configurations for mobile applications. These endpoints allow administrators to control version updates across different app instances (customer-app, driver-app, etc.).

**Base URL**: `/api/v1`  
**Authentication**: JWT Bearer Token with `admin` role required for all endpoints

---

## Table of Contents

- [List All Update Configurations](#list-all-update-configurations)
- [Get Update Configuration](#get-update-configuration)
- [Upsert Update Configuration](#upsert-update-configuration)
- [Common Response Format](#common-response-format)
- [Error Responses](#error-responses)
- [Authentication](#authentication)

---

## List All Update Configurations

Retrieve update configurations for all registered applications.

### Endpoint

```
GET /api/v1/admin/updates
```

### Headers

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| `Authorization` | string | Yes | Bearer token with admin role (`Bearer <token>`) |
| `Accept-Language` | string | No | Preferred language (`en` or `ar`). Default: `en` |

### Request Body

None

### Response

**Status Code**: `200 OK`

```json
{
  "success": true,
  "message": "Update configurations fetched",
  "data": [
    {
      "app_key": "customer-app",
      "update_enabled": true,
      "latest_version": "1.5.0",
      "update_type": "required",
      "update_message": "Critical update required",
      "last_updated_at": "2026-04-01T06:00:00Z"
    },
    {
      "app_key": "driver-app",
      "update_enabled": false,
      "latest_version": "2.1.0",
      "update_type": "optional",
      "update_message": "",
      "last_updated_at": "2026-03-30T09:10:00Z"
    }
  ]
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `app_key` | string | Unique identifier for the application (e.g., `customer-app`, `driver-app`) |
| `update_enabled` | boolean | Whether updates are enabled for this application |
| `latest_version` | string | Latest available version in semantic versioning format (`major.minor.patch`) |
| `update_type` | string | Type of update: `required` or `optional` |
| `update_message` | string | Optional message to display to users (max 500 characters) |
| `last_updated_at` | string (ISO 8601) | Timestamp when the configuration was last modified |

### Error Responses

| Status Code | Description |
|-------------|-------------|
| `401 Unauthorized` | Missing or invalid JWT token |
| `403 Forbidden` | User does not have admin role |

### Example Request

```bash
curl -X GET http://localhost:8080/api/v1/admin/updates \
  -H "Authorization: Bearer <admin_token>" \
  -H "Accept-Language: en"
```

---

## Get Update Configuration

Retrieve the update configuration for a specific application.

### Endpoint

```
GET /api/v1/admin/updates/{app_key}
```

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `app_key` | string | Yes | Application key identifying the target app. Any non-empty string is accepted for upsert and will be created automatically if it does not already exist (for example: `customer-app`, `driver-app`, `partner-app-v2`). |

### Headers

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| `Authorization` | string | Yes | Bearer token with admin role (`Bearer <token>`) |
| `Accept-Language` | string | No | Preferred language (`en` or `ar`). Default: `en` |

### Request Body

None

### Response

**Status Code**: `200 OK`

```json
{
  "success": true,
  "message": "Update configuration fetched",
  "data": {
    "app_key": "customer-app",
    "update_enabled": true,
    "latest_version": "1.5.0",
    "update_type": "required",
    "update_message": "Critical update required",
    "last_updated_at": "2026-04-01T06:00:00Z"
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `app_key` | string | Unique identifier for the application |
| `update_enabled` | boolean | Whether updates are enabled for this application |
| `latest_version` | string | Latest available version in semantic versioning format (`major.minor.patch`) |
| `update_type` | string | Type of update: `required` or `optional` |
| `update_message` | string | Optional message to display to users (max 500 characters) |
| `last_updated_at` | string (ISO 8601) | Timestamp when the configuration was last modified |

### Error Responses

| Status Code | Description |
|-------------|-------------|
| `400 Bad Request` | Missing `app_key` path parameter |
| `401 Unauthorized` | Missing or invalid JWT token |
| `403 Forbidden` | User does not have admin role |
| `404 Not Found` | No update configuration found for the specified `app_key` |

### Example Request

```bash
curl -X GET http://localhost:8080/api/v1/admin/updates/customer-app \
  -H "Authorization: Bearer <admin_token>" \
  -H "Accept-Language: en"
```

---

## Upsert Update Configuration

Create or update the update configuration for a specific application. This endpoint supports both creation of new configurations and updates to existing ones.

### Endpoint

```
PUT /api/v1/admin/updates/{app_key}
```

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `app_key` | string | Yes | Application key identifying the target app. Must match a registered, active application in the database (e.g., `customer-app`, `driver-app`). Returns `404` if the app doesn't exist or is inactive. |

### Headers

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| `Authorization` | string | Yes | Bearer token with admin role (`Bearer <token>`) |
| `Accept-Language` | string | No | Preferred language (`en` or `ar`). Default: `en` |
| `Content-Type` | string | Yes | Must be `application/json` |

### Request Body

**Content-Type**: `application/json`

```json
{
  "update_enabled": true,
  "latest_version": "1.5.0",
  "update_type": "required",
  "update_message": "Critical update required"
}
```

### Request Fields

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `update_enabled` | boolean | Yes | Whether updates are enabled for this application | — |
| `latest_version` | string | Yes | Latest available version | Must be valid semantic version (`major.minor.patch`), minimum 5 characters |
| `update_type` | string | Yes | Type of update | Enum: `optional`, `required` |
| `update_message` | string | No | Message to display to users | Maximum 500 characters |

### Response

**Status Code**: `200 OK`

```json
{
  "success": true,
  "message": "Update configuration saved",
  "data": {
    "app_key": "customer-app",
    "update_enabled": true,
    "latest_version": "1.5.0",
    "update_type": "required",
    "update_message": "Critical update required",
    "last_updated_at": "2026-04-01T06:00:00Z"
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `app_key` | string | Unique identifier for the application |
| `update_enabled` | boolean | Whether updates are enabled for this application |
| `latest_version` | string | Latest available version in semantic versioning format (`major.minor.patch`) |
| `update_type` | string | Type of update: `required` or `optional` |
| `update_message` | string | Optional message to display to users |
| `last_updated_at` | string (ISO 8601) | Timestamp when the configuration was last modified |

### Error Responses

| Status Code | Description |
|-------------|-------------|
| `400 Bad Request` | Invalid request body, invalid semantic version format, or invalid `update_type` value |
| `401 Unauthorized` | Missing or invalid JWT token |
| `403 Forbidden` | User does not have admin role |
| `500 Internal Server Error` | Failed to resolve or create application key, or failed to save configuration |

### Example Request

```bash
curl -X PUT http://localhost:8080/api/v1/admin/updates/customer-app \
  -H "Authorization: Bearer <admin_token>" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "update_enabled": true,
    "latest_version": "1.5.0",
    "update_type": "required",
    "update_message": "Critical update required"
  }'
```

---

## Common Response Format

All endpoints return responses using a standard envelope format:

| Field | Type | Description |
|-------|------|-------------|
| `success` | boolean | Indicates whether the request was successful |
| `message` | string | Human-readable message describing the result |
| `data` | object \| array | Response payload (varies by endpoint) |

---

## Error Responses

Errors follow the same envelope format:

```json
{
  "success": false,
  "message": "Error description"
}
```

### Error Codes

| HTTP Status | Meaning |
|-------------|---------|
| `400` | Client error — invalid request body, missing required parameters, or invalid format |
| `401` | Authentication required — missing or invalid JWT token |
| `403` | Authorization failed — user does not have the required `admin` role |
| `404` | Resource not found — configuration or application key does not exist |

---

## Authentication

All endpoints require a valid JWT bearer token with the `admin` role. Include the token in the `Authorization` header:

```
Authorization: Bearer <jwt_token>
```

### Obtaining an Admin Token

Authenticate via the login endpoint with admin credentials to receive a JWT token. The token must include the `admin` role claim.

---

## Application Key Behavior

For `PUT /api/v1/admin/updates/{app_key}`:

- Any non-empty `app_key` string is accepted.
- If the `app_key` does not exist, the backend auto-creates the application row and then upserts the configuration.
- The key is immutable within this endpoint because it is taken only from the path parameter (it is **not** accepted in the request body).

The system still seeds the following default applications:

| App Key | Display Name | Description |
|---------|--------------|-------------|
| `customer-app` | Customer App | Customer-facing mobile application |
| `driver-app` | Driver App | Driver-facing mobile application |

> **Important**:
> - Application keys are case-sensitive and stored exactly as provided.
> - For admin upsert (`PUT /admin/updates/{app_key}`), unknown keys are created automatically and marked active.
> - For read/check endpoints, unknown or inactive keys can still return `404 Not Found` depending on endpoint behavior.

---

## Validation Rules

### Semantic Versioning

All version fields (`latest_version`) must follow strict semantic versioning format:

- Format: `major.minor.patch`
- Example: `1.5.0`, `2.1.3`
- No leading zeros on numeric segments
- Minimum length: 5 characters

### Update Message

- Maximum length: 500 characters
- Optional field (can be empty string)

### Update Type

Must be one of the following values:

- `optional` — Users can skip the update
- `required` — Users must update before continuing

---

## Rate Limiting

API rate limiting may apply based on server configuration. Check with your system administrator for specific rate limits.
