# Data Model: Admin Driver Assignment

This feature introduces a new `driver_profiles` table that extends the core `users` table context, maintaining scalable database relations as per the constitution (`internal/modules/[module]/models`).

## 1. Schema Definitions

### DriverProfile (Table: `driver_profiles`)

| Field | Type | Modifiers | Description |
|---|---|---|---|
| `ID` | UUID | Primary Key | Inherited from `models.BaseModel` |
| `CreatedAt` | Timestamp | | Inherited from `models.BaseModel` |
| `UpdatedAt` | Timestamp | | Inherited from `models.BaseModel` |
| `DeletedAt` | Timestamp | Index | For soft deletes (`models.BaseModel`) |
| `UserID` | UUID | Unique, Foreign Key | Refers to `users.id` |
| `AssignedCityID` | UUID | Optional, Foreign Key | Refers to `cities.id` |
| `MaxConcurrentOrders`| Int | Default `0` | Overrides or supplements global limits |
| `AvailabilityStatus` | Varchar | Default `'offline'` | E.g., 'online', 'offline' |
| `PlatformCommission` | Decimal | Optional | Commission % taken per order (e.g. `10.5` for 10.5%) |
| `VehicleType` | Varchar | Optional | e.g. 'car', 'bike' |
| `LicensePlate` | Varchar | Optional | Driver's vehicle identifier |

*(Note: Users table currently tracks phone_number and it is mandated as required per research.md)*

## 2. Relationships

- `User` **HasOne** `DriverProfile`
- `DriverProfile` **BelongsTo** `User`
- `DriverProfile` **BelongsTo** `City`

## 3. Validations & Constraints

- `MaxConcurrentOrders` must be $\ge 0$.
- `AvailabilityStatus` must strictly validate via DTO/ORM enums ('online', 'offline').
- `PlatformCommission` strictly bounds between `0` and `100`.
- All fields except for ID and dates rely on the Admin endpoints to seed/update initially (except AvailabilityStatus, which the driver can mutate).

## 4. Migrations

Filename format: `YYYYMMDDHHMMSS_create_driver_profiles.sql` (using goose).
Should enclose a clean `CREATE TABLE` and a `DROP TABLE` across `+goose Up` and `+goose Down` limits.
