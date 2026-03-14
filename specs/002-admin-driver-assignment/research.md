# Research & Decisions: Admin Driver Assignment

## 1. Data Mode Strategy for Driver Profile
**Decision**: Create a separate `driver_profiles` table linked via a one-to-one relationship to the `users` table instead of adding nullable columns to the `users` table.
**Rationale**: This aligns with the "best practices / scalable approach separate tables is needed" user requirement. It keeps the core `users` table clean and lean. Driver-specific data (city, max orders, commission, vehicle info) only exists when a user has the `driver` role, preventing null bloat in the users table.
**Alternatives considered**: Nullable columns in the `users` table or a generic JSONB metadata column. Both rejected due to strict relational best practices and the User instruction.

## 2. API Message Translation (i18n)
**Decision**: All API responses related to driver configuration and errors must use i18n dictionary lookups before returning via `responses.OK` or `responses.Error` (which wraps `AppError`).
**Rationale**: Meets project constitution requirement: "Multi-language support (English and Arabic) MUST be accounted for in any feature that surfaces user-visible text" and user specifically requested "all api message should be translated using the i18n".
**Alternatives considered**: Hardcoded English errors. Rejected as unconstitutional and contrary to explicit requirements.

## 3. Profile Endpoint Extension
**Decision**: The existing user profile endpoint (likely in the `user` or `auth` module) will be updated to eagerly load or fetch the `DriverProfile` data if the authenticated user's role is `driver`.
**Rationale**: Direct answer to user request: "the profile endpoint should return the full user profile with the driver profile if the user have the role driver".
**Alternatives considered**: A separate `/api/v1/driver/profile` endpoint. Rejected to ensure a single, unified profile payload for clients.

## 4. Phone Number and Vehicle Info constraints
**Decision**: In the core `users` model, phone number tracking should be mandatory (if not already), but vehicle data in `driver_profiles` (like `vehicle_type`, `license_plate`) will be optional.
**Rationale**: User preference: "the driver phone number is required but vichele data are optional".
**Alternatives considered**: Making vehicle data mandatory. Rejected per user override.
