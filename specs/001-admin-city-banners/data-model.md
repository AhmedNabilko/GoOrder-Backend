# Data Model: Admin City Banners

## Entity: Banner

- **Purpose**: Represents a promotional banner managed by admins and assigned to one city for carousel display.

## Fields

- `id` (UUID, required, unique)
- `city_id` (UUID, required, foreign key to City)
- `image_url` (string, optional)
- `action_url` (string, optional, URL/deep-link format)
- `heading` (string, optional)
- `description` (string, optional)
- `overlay_color` (string, optional, color format validation)
- `display_order` (integer, optional)
- `is_active` (boolean, required, default true)
- `created_at` (timestamp, required)
- `updated_at` (timestamp, required)
- `deleted_at` (timestamp, optional; soft delete)

## Validation Rules

- `city_id` MUST reference an existing city.
- At least one of `image_url` or `heading` MUST be present on create/update.
- `action_url`, when provided, MUST be a valid URL/deep-link string.
- `overlay_color`, when provided, MUST match the accepted color format policy.
- `display_order`, when provided, MUST be non-negative.
- Non-admin users MUST NOT create/update/delete banners.

## Relationships

- **City 1 -> N Banner**: A city can have multiple banners concurrently.
- Each banner belongs to exactly one city.

## State Model

- `active`: Visible in end-user city banner retrieval.
- `inactive`: Hidden from end-user city banner retrieval but visible in admin listings.
- `deleted` (soft): Excluded from normal active/admin lists unless explicitly queried for audit.

## State Transitions

- `active -> inactive`: Admin deactivates banner.
- `inactive -> active`: Admin reactivates banner.
- `active|inactive -> deleted`: Admin deletes banner.

## Ordering Semantics

- If `display_order` is set, banners are sorted ascending by `display_order`.
- If `display_order` is absent, ordering falls back to existing platform default listing behavior.

## API-Facing DTO Shapes (Conceptual)

- **Create Banner Input**: `city_id` + optional content fields + optional `image` file + optional `display_order` + optional `is_active`.
- **Update Banner Input**: Partial update of optional fields, including image replacement and active status toggling.
- **Banner Output**: All persisted fields plus computed city linkage metadata needed by clients.
