# Quickstart: Admin and Owner Analytics

1. Review the analytics spec and plan in `specs/001-admin-owner-analytics/`.
2. Add the new `internal/modules/analytics/` module with handler, service, repository, and dto layers.
3. Wire the admin analytics endpoint for platform-wide scope.
4. Wire the store-scoped endpoint for store owners and admin users.
5. Keep all date calculations in UTC and reject unsupported timezone inputs.
6. Use repository-level aggregate queries for summary and chart data.
7. Add colocated tests for access control, scope filtering, and date-range behavior.
8. Validate the response shape against the endpoint contracts.
