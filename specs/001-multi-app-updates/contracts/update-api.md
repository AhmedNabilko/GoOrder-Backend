# API Contract: Multi-App Update Module

Base path: `/api/v1`

## Public Endpoint

### Check update status
- Method: `POST`
- Path: `/updates/check`
- Auth: Public

Request body:
```json
{
  "app_key": "customer-app",
  "current_version": "1.4.2"
}
```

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

Error responses:
- `400` invalid payload (missing app_key/current_version, invalid semver format)
- `404` unknown app key

## Admin Endpoints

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
- `400` invalid semver or invalid enum value
- `401` unauthenticated
- `403` non-admin role
- `404` unknown app key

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
      "last_updated_at": "2026-04-01T06:00:00Z"
    },
    {
      "app_key": "driver-app",
      "update_enabled": false,
      "latest_version": "2.1.0",
      "update_type": "optional",
      "last_updated_at": "2026-03-30T09:10:00Z"
    }
  ]
}
```

## Contract Rules
- `app_key` is canonical for all update reads/writes.
- `latest_version` and `current_version` must be strict semver (`major.minor.patch`).
- Only one active configuration is allowed per app key.
- Responses follow common response envelope (`success`, `message`, `data`).
