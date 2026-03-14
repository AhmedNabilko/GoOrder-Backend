# Quickstart: Driver Profile Assignment
This feature enhances Admin and Driver boundaries in the GoOrder backend by enforcing isolated profile configuration and strict tracking of a user's `driver` attributes. 

## Flow Overview
1.  Admin sets a Driver's Profile fields (`POST` or `PUT /api/v1/admin/drivers/:id/profile`).
2.  Assigned Driver toggles availability (`PATCH /api/v1/driver/status`).
3.  Admin can query driver availability/details.

Note:
* Validation: DTO structs validate maximum lengths and valid ranges.
* i18n Translation: Returns `errors.NotFound("driver_not_found", nil)` or similar translated context matching the user's `Accept-Language` or Redis cache preferences.
