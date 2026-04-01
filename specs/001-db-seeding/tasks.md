# Implementation Tasks: Database Demo Data Seeding

**Feature**: 001-db-seeding  
**Branch**: `001-db-seeding`  
**Date**: 2026-04-01

## Overview

This document breaks down the implementation of the database seeding CLI tool into concrete, executable tasks organized by user story priority. Each phase delivers an independently testable increment of functionality.

**Total Entities**: 653 (8 users, 3 cities, 9 categories, 5 stores, 25 menu items, 50 option groups, 150 option values, 3 drivers, 4 addresses, 20 translations + all bilingual translations)

**Performance Goal**: Complete seeding in <30 seconds

---

## Phase 1: Setup & Infrastructure

**Goal**: Set up CLI project structure and shared utilities for seeding.

**Tasks**:

- [X] T001 Create CLI entry point at `cmd/seed/main.go` with database connection initialization
- [X] T002 [P] Create shared demo data constants file at `internal/seed/data.go` (email patterns, shared password constant)
- [X] T003 [P] Create idempotency check helper function in `internal/seed/utils.go` (checks for demo-customer@goorder.local)
- [X] T004 Add Makefile target `seed` that runs `go run cmd/seed/main.go`
- [X] T005 Add Makefile target `seed-reset` that drops database, runs migrations, then seeds

**Deliverables**: CLI command structure ready, can run `make seed` without errors (even if no seeding logic yet)

---

## Phase 2: Foundational - Core Data Prerequisites (Blocking for all stories)

**Goal**: Implement foundational data creation that ALL user stories depend on.

**Tasks**:

- [X] T006 [US1] Implement user seeding function in `internal/seed/users.go` creating 8 demo users (2 customers, 5 store owners, 2 drivers, 1 admin) with hashed passwords using `hash.HashPassword()`
- [X] T007 [US1] Implement city seeding function in `internal/seed/cities.go` creating 3 cities (Cairo, Alexandria, Giza) with coordinates and delivery settings
- [X] T008 [US1] Implement city translation seeding in `internal/seed/cities.go` creating 6 translations (3 cities × 2 languages for name field)
- [X] T009 [US1] Implement category seeding function in `internal/seed/categories.go` creating 9 hierarchical categories (3 parents + 6 children) with bilingual translations
- [X] T010 [US1] Implement category translation seeding in `internal/seed/categories.go` creating 36 translations (9 categories × 2 fields × 2 languages)

**Independent Test - Phase 2**:
```bash
# Run seeding
make seed

# Verify foundational data
psql goorder_db -c "SELECT COUNT(*) FROM users WHERE email LIKE 'demo-%@goorder.local';" # Expected: 8
psql goorder_db -c "SELECT COUNT(*) FROM cities;" # Expected: 3
psql goorder_db -c "SELECT COUNT(*) FROM city_translations;" # Expected: 6
psql goorder_db -c "SELECT COUNT(*) FROM categories;" # Expected: 9
psql goorder_db -c "SELECT COUNT(*) FROM category_translations;" # Expected: 36
```

**Deliverables**: Database contains users, cities, and categories needed by subsequent stories

---

## Phase 3: User Story 1 - Core Demo Data Foundation (P1)

**Goal**: Populate database with basic stores and menu items with bilingual content, enabling frontend auth and browsing tests.

**Why this priority**: Foundation for all frontend development - unblocks authentication flows, store browsing, and product display testing.

**Independent Test**: Customer can log in, browse stores filtered by city, view products with English/Arabic names based on language preference.

### Tasks

- [ ] T011 [P] [US1] Implement store seeding function in `internal/seed/stores.go` creating 5 approved stores across different categories and cities
- [ ] T012 [P] [US1] Implement store translation seeding in `internal/seed/stores.go` creating 20 translations (5 stores × 2 fields × 2 languages)
- [ ] T013 [US1] Implement menu item seeding function in `internal/seed/menu_items.go` creating 25 menu items (5 per store) with base prices
- [ ] T014 [US1] Implement menu item translation seeding in `internal/seed/menu_items.go` creating 100 translations (25 items × 2 fields × 2 languages)
- [ ] T015 [US1] Implement menu item image seeding in `internal/seed/menu_items.go` creating 15 images (~60% of items with placeholder URLs)
- [ ] T016 [US1] Update CLI main function in `cmd/seed/main.go` to call seeding functions in dependency order: users → cities → categories → stores → menu items
- [ ] T017 [US1] Add structured logging to `cmd/seed/main.go` with entity counts and execution timing

### Acceptance Tests

Run after completing this phase:

```bash
# 1. Fresh database seeding
dropdb goorder_db && createdb goorder_db
make migrate-docker-up
make seed

# 2. Verify at least 3 users with different roles
psql goorder_db -c "SELECT email, role FROM users WHERE email LIKE 'demo-%' ORDER BY role;"
# Expected: at least 1 customer, 1 store_owner, 1 admin

# 3. Verify at least 2 cities with bilingual names
psql goorder_db -c "SELECT c.id, ct.value, ct.lang FROM cities c JOIN city_translations ct ON c.id = ct.city_id WHERE ct.field = 'name' ORDER BY c.id, ct.lang;"
# Expected: 3 cities × 2 languages = 6 rows

# 4. Verify at least 3 approved stores with bilingual content
psql goorder_db -c "SELECT s.id, st.value, st.lang FROM stores s JOIN store_translations st ON s.id = st.store_id WHERE s.status = 'approved' AND st.field = 'name' ORDER BY s.id, st.lang;"
# Expected: 5 stores × 2 languages = 10 rows

# 5. Verify at least 5 menu items per store with bilingual content
psql goorder_db -c "SELECT store_id, COUNT(DISTINCT mi.id) as item_count FROM menu_items mi GROUP BY store_id ORDER BY store_id;"
# Expected: 5 stores with 5 items each

# 6. Test language preference (Arabic user sees Arabic content)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "Accept-Language: ar" \
  -d '{"email": "demo-customer-ar@goorder.local", "password": "Demo@123"}'
# Expected: Success with access token

curl -X GET "http://localhost:8080/api/v1/stores" \
  -H "Authorization: Bearer <token>" \
  -H "Accept-Language: ar"
# Expected: Store names in Arabic (e.g., "جنة البيتزا")
```

**Success Criteria for US1**:
- ✅ At least 3 users (1 customer, 1 store_owner, 1 admin) created with known credentials
- ✅ At least 2 cities exist with bilingual names
- ✅ At least 3 approved stores exist with bilingual names/descriptions
- ✅ At least 5 menu items per store with bilingual content
- ✅ Arabic-preferring user sees Arabic translations

**Deliverables**: Frontend can test login, browse stores, view products with bilingual support

---

## Phase 4: User Story 2 - Advanced Menu Features (P2)

**Goal**: Add option groups with price adjustments and hierarchical categories to enable product customization UI testing.

**Why this priority**: Once basic browsing works, frontend needs product customization (sizes, add-ons) to test cart calculations and ordering flows.

**Independent Test**: Specific product (e.g., "Margherita Pizza") displays 2 option groups (Size variant, Extra Toppings add-on) with correct price adjustments and bilingual labels.

### Tasks

- [ ] T018 [P] [US2] Implement option group seeding in `internal/seed/option_groups.go` creating 50 option groups (2 per menu item: 1 required variant, 1 optional add-on)
- [ ] T019 [P] [US2] Implement option group translation seeding in `internal/seed/option_groups.go` creating 100 translations (50 groups × 1 field × 2 languages)
- [ ] T020 [P] [US2] Implement option value seeding in `internal/seed/option_values.go` creating 150 option values (3 per group with positive/negative price adjustments)
- [ ] T021 [P] [US2] Implement option value translation seeding in `internal/seed/option_values.go` creating 300 translations (150 values × 1 field × 2 languages)
- [ ] T022 [US2] Update CLI main function in `cmd/seed/main.go` to call option group and value seeding after menu items
- [ ] T023 [US2] Add batch insert optimization using `CreateInBatches(50)` for option values in `internal/seed/option_values.go`

### Acceptance Tests

Run after completing this phase:

```bash
# 1. Run seeding
make seed

# 2. Verify at least 30% of products have option groups
psql goorder_db -c "SELECT COUNT(DISTINCT menu_item_id) * 100.0 / (SELECT COUNT(*) FROM menu_items) as percentage FROM menu_item_option_groups;"
# Expected: >= 30%

# 3. Verify required variants and optional add-ons exist
psql goorder_db -c "SELECT is_required, COUNT(*) FROM menu_item_option_groups GROUP BY is_required;"
# Expected: Both true (required) and false (optional) with counts

# 4. Verify price adjustments (positive and negative)
psql goorder_db -c "SELECT price_adjustment, COUNT(*) FROM menu_item_option_values WHERE price_adjustment < 0 GROUP BY price_adjustment;"
# Expected: At least one negative adjustment (e.g., -10.00 for Small size)

psql goorder_db -c "SELECT price_adjustment, COUNT(*) FROM menu_item_option_values WHERE price_adjustment > 0 GROUP BY price_adjustment;"
# Expected: Multiple positive adjustments (e.g., +8.00 for Extra Cheese)

# 5. Verify bilingual option group labels
psql goorder_db -c "SELECT og.id, ogt.value, ogt.lang FROM menu_item_option_groups og JOIN menu_item_option_group_translations ogt ON og.id = ogt.option_group_id WHERE ogt.field = 'name' AND og.menu_item_id = (SELECT id FROM menu_items LIMIT 1) ORDER BY og.id, ogt.lang;"
# Expected: Each option group has en + ar translations

# 6. Verify at least 50% of products have primary images
psql goorder_db -c "SELECT COUNT(DISTINCT menu_item_id) * 100.0 / (SELECT COUNT(*) FROM menu_items) as percentage FROM menu_item_images WHERE is_primary = true;"
# Expected: >= 50%

# 7. Verify hierarchical categories (2 levels)
psql goorder_db -c "SELECT parent.slug as parent_slug, child.slug as child_slug FROM categories parent JOIN categories child ON child.parent_id = parent.id ORDER BY parent.slug, child.slug;"
# Expected: Parent-child relationships (e.g., food-beverages → pizza)

# 8. Test price calculation via API
curl -X GET "http://localhost:8080/api/v1/menu-items/<margherita-pizza-id>" \
  -H "Authorization: Bearer <token>" \
  -H "Accept-Language: en"
# Expected: base_price + option groups with price_adjustment values
```

**Success Criteria for US2**:
- ✅ At least 30% of products have option groups (required + optional)
- ✅ Price adjustments (positive and negative) correctly stored
- ✅ At least 50% of products have primary images
- ✅ Products organized into 2-level hierarchical categories
- ✅ All option groups and values have bilingual labels

**Deliverables**: Frontend can test product customization UI, cart price calculations with options

---

## Phase 5: User Story 3 - Driver and City Assignment (P3)

**Goal**: Create driver profiles with city assignments and vehicle info for driver management UI testing.

**Why this priority**: Lower priority than customer flows, but essential for complete order lifecycle testing and admin panel features.

**Independent Test**: At least 2 driver users exist with complete profiles (city assignment, vehicle info, availability status).

### Tasks

- [ ] T024 [P] [US3] Implement driver profile seeding in `internal/seed/drivers.go` creating 3 driver profiles assigned across cities (Cairo, Alexandria, Giza)
- [ ] T025 [P] [US3] Implement user address seeding in `internal/seed/addresses.go` creating 4 addresses (2 per customer user) linked to cities
- [ ] T026 [US3] Update CLI main function in `cmd/seed/main.go` to call driver and address seeding after stores

### Acceptance Tests

Run after completing this phase:

```bash
# 1. Run seeding
make seed

# 2. Verify at least 3 drivers with different availability statuses
psql goorder_db -c "SELECT u.email, dp.availability_status, dp.vehicle_type FROM users u JOIN driver_profiles dp ON u.id = dp.user_id ORDER BY u.email;"
# Expected: 3 drivers with mixed online/offline statuses

# 3. Verify each driver is assigned to a city
psql goorder_db -c "SELECT u.email, c.country_code, ct.value as city_name FROM users u JOIN driver_profiles dp ON u.id = dp.user_id JOIN cities c ON dp.assigned_city_id = c.id JOIN city_translations ct ON c.id = ct.city_id WHERE ct.field = 'name' AND ct.lang = 'en' ORDER BY u.email;"
# Expected: Each driver has a city assignment

# 4. Verify at least 50% of drivers have vehicle information
psql goorder_db -c "SELECT COUNT(*) * 100.0 / (SELECT COUNT(*) FROM driver_profiles) as percentage FROM driver_profiles WHERE vehicle_type IS NOT NULL;"
# Expected: >= 50%

# 5. Verify user addresses linked to cities
psql goorder_db -c "SELECT a.label, a.city, u.email FROM addresses a JOIN users u ON a.user_id = u.id WHERE u.role = 'customer' ORDER BY u.email, a.label;"
# Expected: 2 addresses per customer (e.g., Home, Work)

# 6. Test driver profile retrieval via API
curl -X GET "http://localhost:8080/api/v1/drivers/<driver-id>/profile" \
  -H "Authorization: Bearer <admin-token>"
# Expected: Driver profile with city, vehicle info, availability status
```

**Success Criteria for US3**:
- ✅ At least 3 drivers exist with different availability statuses
- ✅ Each driver assigned to specific city matching stores
- ✅ Vehicle information populated for at least 50% of drivers
- ✅ User addresses created for customer accounts

**Deliverables**: Frontend can test driver management interfaces, order assignment flows

---

## Phase 6: User Story 4 - System Translations (P4)

**Goal**: Populate system-wide translation keys for validation, auth, error, and notification messages.

**Why this priority**: While important for polished UX, can be added incrementally. Core functionality testable with English-only messages initially.

**Independent Test**: Trigger validation error and verify message returned in both English and Arabic based on user language preference.

### Tasks

- [ ] T027 [P] [US4] Implement system translation seeding in `internal/seed/translations.go` creating 20 translation keys across categories (auth, validation, error, notification)
- [ ] T028 [US4] Update CLI main function in `cmd/seed/main.go` to call translation seeding (can be done in parallel with other entities)

### Acceptance Tests

Run after completing this phase:

```bash
# 1. Run seeding
make seed

# 2. Verify at least 20 translation keys exist in both languages
psql goorder_db -c "SELECT category, COUNT(*) FROM translations GROUP BY category ORDER BY category;"
# Expected: auth (5), error (5), notification (4), validation (6) = 20 total

# 3. Verify each key has both en and ar translations
psql goorder_db -c "SELECT key, en, ar FROM translations WHERE category = 'auth' ORDER BY key;"
# Expected: Each row has non-null en and ar values

# 4. Test error message translation via API (English)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Accept-Language: en" \
  -d '{"email": "invalid", "password": "wrong"}'
# Expected: Error message in English (e.g., "Invalid email format")

# 5. Test error message translation via API (Arabic)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Accept-Language: ar" \
  -d '{"email": "invalid", "password": "wrong"}'
# Expected: Error message in Arabic (e.g., "صيغة البريد الإلكتروني غير صالحة")

# 6. Verify default fallback to English for users without language preference
curl -X POST http://localhost:8080/api/v1/auth/login \
  -d '{"email": "invalid", "password": "wrong"}'
# Expected: Error message in English (default)
```

**Success Criteria for US4**:
- ✅ At least 20 translation keys exist in both English and Arabic
- ✅ Messages returned in correct language matching user preference
- ✅ English used as default fallback

**Deliverables**: Frontend can test multilingual error handling and UI messages

---

## Phase 7: Polish & Cross-Cutting Concerns

**Goal**: Finalize idempotency, error handling, performance optimization, and documentation.

### Tasks

- [ ] T029 Implement idempotency check at start of `cmd/seed/main.go` main function (check for demo-customer@goorder.local, exit early if found)
- [ ] T030 [P] Add comprehensive error handling and logging throughout all seed functions (log errors with context, continue on non-critical failures)
- [ ] T031 [P] Optimize performance for large datasets: add batch inserts for option values (already in T023), minimize DB round-trips
- [ ] T032 Add execution timing to CLI output in `cmd/seed/main.go` (start timer at beginning, print elapsed time at end)
- [ ] T033 Update `specs/001-db-seeding/quickstart.md` with final demo account credentials and testing instructions (if not already complete)
- [ ] T034 Add seed-reset Makefile target that drops database, runs migrations, then seeds
- [ ] T035 Test idempotency: Run `make seed` twice consecutively and verify no duplicates created, exit code 0 both times
- [ ] T036 Test partial failure recovery: Manually delete some entities (e.g., stores), re-run `make seed`, verify stores recreated without duplicating users/cities
- [ ] T037 Verify performance: Run `make seed` on fresh database and confirm completion in <30 seconds
- [ ] T038 Final validation: Run all acceptance tests from all user stories and verify 100% pass

### Final Verification Checklist

After completing all phases, verify:

```bash
# 1. Entity counts
psql goorder_db -c "
SELECT 
  (SELECT COUNT(*) FROM users WHERE email LIKE 'demo-%') as users,
  (SELECT COUNT(*) FROM cities) as cities,
  (SELECT COUNT(*) FROM city_translations) as city_trans,
  (SELECT COUNT(*) FROM categories) as categories,
  (SELECT COUNT(*) FROM category_translations) as cat_trans,
  (SELECT COUNT(*) FROM stores) as stores,
  (SELECT COUNT(*) FROM store_translations) as store_trans,
  (SELECT COUNT(*) FROM menu_items) as menu_items,
  (SELECT COUNT(*) FROM menu_item_translations) as menu_trans,
  (SELECT COUNT(*) FROM menu_item_images) as images,
  (SELECT COUNT(*) FROM menu_item_option_groups) as opt_groups,
  (SELECT COUNT(*) FROM menu_item_option_group_translations) as og_trans,
  (SELECT COUNT(*) FROM menu_item_option_values) as opt_values,
  (SELECT COUNT(*) FROM menu_item_option_value_translations) as ov_trans,
  (SELECT COUNT(*) FROM driver_profiles) as drivers,
  (SELECT COUNT(*) FROM addresses) as addresses,
  (SELECT COUNT(*) FROM translations) as sys_trans;
"
# Expected: 8, 3, 6, 9, 36, 5, 20, 25, 100, 15, 50, 100, 150, 300, 3, 4, 20

# 2. Total entities
# Expected: 653 (sum of above)

# 3. Foreign key integrity
psql goorder_db -c "SELECT COUNT(*) FROM stores WHERE owner_id NOT IN (SELECT id FROM users);"
# Expected: 0 (no orphaned stores)

psql goorder_db -c "SELECT COUNT(*) FROM menu_items WHERE store_id NOT IN (SELECT id FROM stores);"
# Expected: 0 (no orphaned menu items)

# 4. Translation completeness (100%)
psql goorder_db -c "
SELECT 
  (SELECT COUNT(DISTINCT store_id) FROM store_translations WHERE lang = 'en') = 
  (SELECT COUNT(DISTINCT store_id) FROM store_translations WHERE lang = 'ar') as stores_complete,
  (SELECT COUNT(DISTINCT menu_item_id) FROM menu_item_translations WHERE lang = 'en') = 
  (SELECT COUNT(DISTINCT menu_item_id) FROM menu_item_translations WHERE lang = 'ar') as items_complete;
"
# Expected: true, true (all entities have both languages)

# 5. Demo login test
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "demo-customer@goorder.local", "password": "Demo@123"}'
# Expected: 200 OK with access_token

# 6. Idempotency test
make seed
# Expected: "Demo data already exists, skipping" message, exit code 0

# 7. Performance test
time make seed-reset
# Expected: Total time < 30 seconds
```

**Deliverables**: Production-ready seeding script with idempotency, error handling, performance optimization, and complete documentation

---

## Dependencies & Execution Strategy

### Story Dependencies

```
Phase 1 (Setup) → Phase 2 (Foundational)
                     ↓
                 Phase 3 (US1) ← MVP Scope
                     ↓
                 Phase 4 (US2)
                     ↓
                 Phase 5 (US3)
                     ↓
                 Phase 6 (US4)
                     ↓
                 Phase 7 (Polish)
```

**Critical Path**: Phases 1 → 2 → 3 must complete sequentially. Phases 4-6 can potentially run in parallel once Phase 3 completes (if working on different files).

### Parallelization Opportunities

**Within Phase 2** (after users/cities/categories created):
- T006, T007, T009 can be implemented in parallel (different files)

**Within Phase 3** (after Phase 2 complete):
- T011 (stores) and T013 (menu items) are sequential (menu items need stores)
- T012 (store translations) must follow T011

**Within Phase 4**:
- T018, T020 can be implemented in parallel (different files: option_groups.go, option_values.go)
- T019, T021 must follow their respective entity creation

**Within Phase 5**:
- T024 (drivers) and T025 (addresses) can run in parallel (different files, no dependencies)

**Within Phase 7**:
- T030 (error handling) and T031 (performance) can be implemented in parallel (different concerns)

### Recommended MVP Scope

**Phase 1 + Phase 2 + Phase 3 (User Story 1)** = Minimum Viable Product

This delivers:
- 8 demo users (customer, store_owner, admin, driver)
- 3 cities with bilingual names
- 9 hierarchical categories
- 5 stores with bilingual content
- 25 menu items with bilingual content and images
- Working CLI tool with idempotency and logging

**Value**: Frontend can immediately test authentication, store browsing, product display, and language switching.

**Estimated Effort**: ~8-12 hours for MVP (38 tasks total through Phase 3)

**Incremental Delivery**:
1. **Week 1**: MVP (Phases 1-3) → Frontend unblocked for basic testing
2. **Week 2**: Phase 4 (US2) → Product customization testing enabled
3. **Week 3**: Phases 5-6 (US3, US4) → Complete feature set
4. **Week 4**: Phase 7 (Polish) → Production-ready

---

## Task Summary

| Phase | User Story | Task Count | Parallel Tasks | Estimated Effort |
|-------|------------|------------|----------------|------------------|
| Phase 1 | Setup | 5 | 2 | 2 hours |
| Phase 2 | Foundational | 5 | 0 | 3 hours |
| Phase 3 | US1 (P1) | 7 | 2 | 4 hours |
| Phase 4 | US2 (P2) | 6 | 4 | 3 hours |
| Phase 5 | US3 (P3) | 3 | 2 | 2 hours |
| Phase 6 | US4 (P4) | 2 | 1 | 1 hour |
| Phase 7 | Polish | 10 | 4 | 3 hours |
| **Total** | | **38 tasks** | **15 parallelizable** | **18 hours** |

**MVP (Phases 1-3)**: 17 tasks, ~9 hours  
**Post-MVP (Phases 4-7)**: 21 tasks, ~9 hours

---

## Format Validation

✅ All 38 tasks follow the required checklist format:
- `- [ ]` checkbox prefix
- Sequential Task ID (T001-T038)
- `[P]` marker for parallelizable tasks (15 tasks)
- `[US1]`, `[US2]`, `[US3]`, `[US4]` labels for user story tasks (23 tasks)
- Clear description with exact file paths
- Organized by phase/user story
- Dependencies clearly documented

✅ Independent test criteria defined for each user story phase
✅ Parallel execution opportunities identified per phase
✅ MVP scope clearly defined (Phase 1-3)
✅ Implementation strategy follows incremental delivery model

**Ready for execution!** 🚀
