# Quickstart: Multi-App Update Status Management

## 1) Prepare environment
- Start dependencies: `make docker-up`
- Ensure database is reachable and app env is configured.

## 2) Apply schema changes
- Add and run migrations for update module tables and constraints.
- Run migration command used by the project:
  - `goose -dir migrations postgres "<connection_string>" up`

## 3) Implement module structure
- Create module: `internal/modules/update/`
- Add required layers:
  - `dto/`
  - `models/`
  - `repository/`
  - `service/`
  - `handlers/`

## 4) Add API routes
- Public route for update checks under `/api/v1`.
- Admin routes for update configuration under `/api/v1/admin/...` with JWT + admin RBAC middleware.

## 5) Verify behavior manually
- Public check should work without authentication.
- Admin endpoints should reject non-admin users.
- Unknown app key should return not-found response.
- Invalid version format should return validation error.
- Required update config should produce `update_required=true` for older versions.

## 6) Run test and quality gates
- `make test`
- `make fmt`
- `make lint`

## 7) Contract validation checklist
- Confirm all endpoints and fields in `contracts/update-api.md` match implementation.
- Confirm response envelope uses project response helpers.
