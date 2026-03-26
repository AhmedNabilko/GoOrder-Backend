# GoOrder-Backend Development Guidelines

Auto-generated from all feature plans. Last updated: 2026-03-24

## Active Technologies
- Go 1.21+ + Fiber v2, GORM, go-playground/validator v10, google/uuid, swaggo/swag (001-city-module)
- PostgreSQL 15+ (`cities` + `city_translations` tables, JSONB for `boundary_polygon`) (001-city-module)
- Go 1.21+ + Fiber v2, GORM, go-playground/validator v10, google/uuid, swaggo/swag, aws-sdk-go (S3) (001-menu-module)
- PostgreSQL 15+ — 7 new tables (menu_items, menu_item_translations, menu_item_images, menu_item_option_groups, menu_item_option_group_translations, menu_item_option_values, menu_item_option_value_translations) (001-menu-module)

- Go 1.21+ + Fiber v2, GORM, `go-playground/validator`, `google/uuid` (001-categories-module)

## Project Structure

```text
backend/
frontend/
tests/
```

## Commands

# Add commands for Go 1.21+

## Code Style

Go 1.21+: Follow standard conventions

## Recent Changes
- 001-menu-module: Added Go 1.21+ + Fiber v2, GORM, go-playground/validator v10, google/uuid, swaggo/swag, aws-sdk-go (S3)
- 001-city-module: Added Go 1.21+ + Fiber v2, GORM, go-playground/validator v10, google/uuid, swaggo/swag

- 001-categories-module: Added Go 1.21+ + Fiber v2, GORM, `go-playground/validator`, `google/uuid`

<!-- MANUAL ADDITIONS START -->
<!-- MANUAL ADDITIONS END -->
