# Data Model: Multi-App Update Status Management

## Entity: Application
- Description: Managed mobile app that can receive update status checks.
- Fields:
  - `id` (UUID, primary identifier)
  - `app_key` (string, unique, immutable canonical key)
  - `display_name` (string, required)
  - `is_active` (boolean, required)
  - `created_at` (timestamp)
  - `updated_at` (timestamp)
- Validation rules:
  - `app_key` must be unique and non-empty.
  - `display_name` must be non-empty.
- Relationships:
  - One-to-one active relationship with `UpdateConfiguration`.

## Entity: UpdateConfiguration
- Description: Current active update policy for one app.
- Fields:
  - `id` (UUID, primary identifier)
  - `app_id` (UUID, foreign key to Application)
  - `latest_version` (string, required, semantic version)
  - `update_enabled` (boolean, required)
  - `update_type` (enum: `optional`, `required`)
  - `update_message` (string, optional)
  - `last_updated_at` (timestamp, required)
  - `updated_by` (UUID, admin user ID, required)
- Validation rules:
  - `latest_version` must match `major.minor.patch`.
  - `update_type` required when `update_enabled = true`.
  - Exactly one active configuration per app.
- Relationships:
  - Belongs to one `Application`.

## Entity: UpdateCheckRequest
- Description: Input payload from mobile client requesting update status.
- Fields:
  - `app_key` (string, required)
  - `current_version` (string, required, semantic version)
  - `requested_at` (timestamp, server-generated)
- Validation rules:
  - `app_key` must exist in active applications.
  - `current_version` must match `major.minor.patch`.

## Entity: UpdateCheckResult
- Description: Response payload describing update decision.
- Fields:
  - `update_available` (boolean, required)
  - `update_required` (boolean, required)
  - `target_version` (string, optional when no update)
  - `message` (string, optional)
- Derived behavior:
  - `update_available = true` when configured latest version is greater than `current_version` and update is enabled.
  - `update_required = true` only when `update_available = true` and configuration type is `required`.

## State Transitions

### UpdateConfiguration Lifecycle
1. `NotConfigured` -> `ConfiguredOptional` when admin enables updates with optional type.
2. `NotConfigured` -> `ConfiguredRequired` when admin enables updates with required type.
3. `ConfiguredOptional` <-> `ConfiguredRequired` when admin changes update type.
4. `ConfiguredOptional` -> `Disabled` when admin turns update off.
5. `ConfiguredRequired` -> `Disabled` when admin turns update off.
6. `Disabled` -> `ConfiguredOptional` or `ConfiguredRequired` when admin re-enables updates.

## Volume and Scale Assumptions
- App count is expected to be low-to-moderate (tens to hundreds), with read-heavy traffic from mobile clients.
- Update checks are high-frequency compared to admin writes.
- One active configuration per app keeps lookup constant and predictable.
