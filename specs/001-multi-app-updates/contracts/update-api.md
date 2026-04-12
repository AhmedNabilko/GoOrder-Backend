# API Contract: Multi-App Update Module

Base path: `/api/v1`

## Public Endpoint

### Check update status
- Method: `POST`
- Path: `/updates/check`
- Auth: Public (no authentication required)

Request body:
```json
{
  "app_key": "customer-app",
  "current_version": "1.4.2"
}
```

Field rules:
- `app_key` — required, non-empty string identifying the application.
- `current_version` — required, strict semver `major.minor.patch` (e.g. `1.4.2`). Minimum 5 characters.

Success response (200):
```json
{
  "success": true,
  "message": "Update status fetched",
  "data": {
    "update_available": true,
    "update_required": false,
    "target_version": "1.5.0",
    "message": "New version available"
  }
}
```

No-update response (200):
```json
{
  "success": true,
  "message": "Update status fetched",
  "data": {
    "update_available": false,
    "update_required": false
  }
}
```

Error responses:
- `400` invalid payload — missing `app_key` or `current_version`, or invalid semver format.
  ```json
  {
    "success": false,
    "message": "Invalid semantic version format, expected major.minor.patch"
  }
  ```
- `404` unknown app key — `app_key` does not match any registered application.
  ```json
  {
    "success": false,
    "message": "Unknown application key"
  }
  ```

## Admin Endpoints

All admin endpoints require a valid JWT bearer token and the `admin` role.

### Upsert app update configuration
- Method: `PUT`
- Path: `/admin/updates/{app_key}`
- Auth: JWT + admin role

Request body:
```json
{
  "update_enabled": true,
  "latest_version": "1.5.0",
  "update_type": "required",
  "update_message": "Critical update required"
}
```

Field rules:
- `update_enabled` — required boolean.
- `latest_version` — required, strict semver `major.minor.patch`.
- `update_type` — required, must be `"optional"` or `"required"`.
- `update_message` — optional, max 500 characters.

Success response (200):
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

Error responses:
- `400` invalid semver or invalid `update_type` enum value.
- `401` unauthenticated (missing or invalid JWT).
- `403` non-admin role.
- `404` unknown app key.

### Get one app update configuration
- Method: `GET`
- Path: `/admin/updates/{app_key}`
- Auth: JWT + admin role

Success response (200):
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

Error responses:
- `401` unauthenticated.
- `403` non-admin role.
- `404` unknown app key or no configuration found.

### List all app update configurations
- Method: `GET`
- Path: `/admin/updates`
- Auth: JWT + admin role

Success response (200):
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

Error responses:
- `401` unauthenticated.
- `403` non-admin role.

## Contract Rules
- `app_key` is canonical for all update reads/writes.
- `latest_version` and `current_version` must be strict semver (`major.minor.patch`), no leading zeros on numeric segments.
- Only one active configuration is allowed per app key (unique constraint on `app_id`).
- Responses follow the common response envelope: `success` (bool), `message` (string), `data` (object or array).
- The `target_version` and `message` fields in the check response are omitted when no update is available.
