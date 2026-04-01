# Quickstart: Multi-App Update Status Management

## 1) Prepare environment
- Start dependencies: `make docker-up`
- Ensure database is reachable and app env is configured.

## 2) Apply schema changes
- Run migration to create update configuration tables:
  ```
  goose -dir migrations postgres "<connection_string>" up
  ```

## 3) Verify module structure is in place
The update module lives at `internal/modules/update/` with the following layers:

```
internal/modules/update/
├── dto/              # Request/response data transfer objects
├── models/           # UpdateConfiguration and Application GORM models
├── repository/       # Database access (GORM implementation)
├── service/          # Business logic and semver helpers
├── handlers/         # Fiber HTTP handlers
└── routes.go         # Route registration (public + admin)
```

## 4) Verify routes are registered
Routes are wired in `cmd/api/main.go` via `update.SetupUpdateRoutes(v1, ...)`.

Public (no auth):
- `POST /api/v1/updates/check`

Admin (JWT + admin role):
- `PUT  /api/v1/admin/updates/:app_key`
- `GET  /api/v1/admin/updates/:app_key`
- `GET  /api/v1/admin/updates`

## 5) Manual verification with curl

### 5a. Public check — no update available
```bash
curl -s -X POST http://localhost:8080/api/v1/updates/check \
  -H "Content-Type: application/json" \
  -d '{"app_key": "customer-app", "current_version": "1.4.2"}'
```
Expected: 200 with `update_available: false` if version is current or no config exists.

### 5b. Public check — update required
```bash
curl -s -X POST http://localhost:8080/api/v1/updates/check \
  -H "Content-Type: application/json" \
  -d '{"app_key": "customer-app", "current_version": "1.0.0"}'
```
Expected: 200 with `update_available: true`, `update_required: true`, `target_version` set.

### 5c. Public check — unknown app key
```bash
curl -s -X POST http://localhost:8080/api/v1/updates/check \
  -H "Content-Type: application/json" \
  -d '{"app_key": "nonexistent-app", "current_version": "1.0.0"}'
```
Expected: 404 with message `"Unknown application key"`.

### 5d. Public check — invalid semver
```bash
curl -s -X POST http://localhost:8080/api/v1/updates/check \
  -H "Content-Type: application/json" \
  -d '{"app_key": "customer-app", "current_version": "not-a-version"}'
```
Expected: 400 with semver validation error.

### 5e. Admin upsert configuration
```bash
curl -s -X PUT http://localhost:8080/api/v1/admin/updates/customer-app \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ADMIN_JWT_TOKEN>" \
  -d '{
    "update_enabled": true,
    "latest_version": "1.5.0",
    "update_type": "required",
    "update_message": "Critical update required"
  }'
```
Expected: 200 with saved configuration data.

### 5f. Admin get one configuration
```bash
curl -s http://localhost:8080/api/v1/admin/updates/customer-app \
  -H "Authorization: Bearer <ADMIN_JWT_TOKEN>"
```
Expected: 200 with configuration data.

### 5g. Admin list all configurations
```bash
curl -s http://localhost:8080/api/v1/admin/updates \
  -H "Authorization: Bearer <ADMIN_JWT_TOKEN>"
```
Expected: 200 with array of all configurations.

### 5h. Admin endpoint rejects non-admin
```bash
curl -s -X PUT http://localhost:8080/api/v1/admin/updates/customer-app \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <NON_ADMIN_JWT_TOKEN>" \
  -d '{"update_enabled": true, "latest_version": "1.5.0", "update_type": "optional"}'
```
Expected: 403 forbidden.

## 6) Run test and quality gates
```bash
make test
make fmt
make lint
```

## 7) Contract validation checklist
- All endpoints and fields in `contracts/update-api.md` match the DTO definitions in `internal/modules/update/dto/update_dto.go`.
- Response envelope uses `responses.OK` and `responses.Error` helpers from `internal/common/responses`.
- Semver validation uses strict `major.minor.patch` format (no leading zeros).
- Admin routes are protected by `authMW` (JWT) and `middleware.RequireAdmin()`.
