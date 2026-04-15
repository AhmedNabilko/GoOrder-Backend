#### Login 
- login with phone number
#### Forget password
- reset by email
- reset by phone number
#### Register
- make phone number required
#### Verify account (after registration)
- Verify by email
- Verify by phone number
#### Stores
- Allow multiple images not just cover
- Add social media links
#### Promotions
- Add offer color
- Define specific types like Free Delivery, BOGO, Discount... etc

### Missing modules
- Orders/Cart
- Districts/Zones
- Malls
- Reviews (for malls and stores)
- Notifications (Currently FCM)
- User payment cards (the same functionality as user addresses)

### Store-City relation
- Each store can have multiple branches across cities (or even in the same city)
- City-specific (location-specific) configs like address, numbers, images?, promotions?
- Each store may have branches and each city may have multiple branches of the same store


## Plan: Multi-Phase Delivery Roadmap

**Phase 1: Auth Expansion (highest priority)**

1. Add login by phone alongside email login.
2. Make phone required in registration request validation and service logic.
3. Implement forgot/reset password for both email and phone using OTP.
4. Implement post-registration verification endpoints for email and phone.
5. Enforce verification gate during login (one verified channel minimum).

**Tasks**
  - Extend auth DTOs and user models for phone login and required phone registration.
  - Build OTP service scaffolding and persistence model.
  - Implement OTP delivery adapters for email and SMS.
  - Add forgot-password request and reset flows for email.
  - Add forgot-password request and reset flows for phone.
  - Enforce login verification gate and account verification state checks.
  - Write integration tests for auth, reset, and verification flows.
  - Update API docs and client contract examples.
  - Ensure test verification and backward compatibility with old API.

**Phase 2: Store Enhancements**

1. Add normalized store gallery support (multiple images) while preserving existing logo/cover compatibility.
2. Add social media links (Facebook, Instagram, X, TikTok, website, etc.) to store profile contract.
3. Update owner/admin/public store responses and docs to expose the new fields.

**Tasks**
  - Extend store schema and DTOs to support image gallery entities with gallery image uploads and management APIs.
  - Add social media link fields to store profile and update request/response contracts.
  - Update owner/admin/public store list/detail responses.
  - Write tests for gallery uploads, social link persistence, and backward compatibility.

**Phase 3: Promotions Upgrade**

1. Add color field to promotion campaign model/DTO/API.
2. Introduce explicit promotion subtype taxonomy: free_delivery, discount_fixed, discount_percentage, bogo.
3. Update evaluation/commit logic for BOGO rules and conflict handling.

**Tasks**
  - Extend promotion model/migrations and API contract to include color and subtype fields.
  - Implement free_delivery, fixed and percentage discount, and BOGO evaluation rules.
  - Update checkout evaluation and commit logic.
  - Add tests for each promotion type and edge-case validation.
  - Update promotion docs and examples.
  - Ensure test verification and backward compatibility with old API.

**Phase 4: Districts/Zones**

1. Introduce districts/zones module under city (with optional fee overrides).
2. Add CRUD endpoints for admin zone management and read endpoints for clients.
3. Integrate zone-aware filters into store discovery where needed.

**Tasks**
  - Design zone/district entity and define optional fee override rules.
  - Implement admin CRUD endpoints for creating and updating zones.
  - Integrate zone-aware filters into store discovery.
  - Ensure test verification and backward compatibility with old API.

**Phase 5: Orders and Cart**

1. Implement cart module: add/update/remove items, pricing snapshots, promo application hooks.
2. Implement order module: place order, status transitions, totals, fees, promotion redemption commit.
3. Add transactional boundaries and idempotency for checkout and order placement.
4. Keep branch-aware hooks ready without requiring branch module yet.

**Tasks**
  - Implement cart model and build cart endpoints for add, update, remove, and view.
  - Add pricing snapshot and promo hook integration.
  - Implement order model and checkout flow.
  - Add order placement, status transitions, totals, and fees.
  - Implement transactional safety and idempotent checkout.
  - Ensure test verification and backward compatibility with old API.

**Phase 6: Supporting Modules**

1. Malls module: mall entity, store-to-mall linkage, browse/search endpoints.
2. Reviews module: polymorphic target support (store and mall) with aggregate rating updates.
3. Notifications module (FCM-first): event-driven push notifications, retries, delivery logs.
4. User payment cards module.

**Tasks**
  - Implement mall entity and store-to-mall linkage.
  - Add browse/search endpoints for malls and mall-associated stores.
  - Define reviews model and polymorphic target structure.
  - Implement reviews endpoints for stores and malls.
  - Add FCM notifications skeleton with dispatch and retry logging.
  - Implement user payment card model with crud endpoints.
  - Ensure test verification and backward compatibility with old API.


**Cross-Phase Hardening**
1. API docs and request examples updated per phase.
2. Seed data and test fixtures updated per new schema.
3. Backward compatibility checks for existing mobile/web clients.


