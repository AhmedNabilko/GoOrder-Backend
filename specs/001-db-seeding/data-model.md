# Data Model: Database Demo Data Seeding

**Feature**: 001-db-seeding  
**Date**: 2026-04-01  
**Status**: Complete

## Overview

This document defines the complete data model for demo data seeding, including entity schemas, sample data, and relationships. All entities include bilingual content (English and Arabic) where applicable.

---

## Entity Counts Summary

| Entity Type | Count | Notes |
|------------|-------|-------|
| **Users** | 7 | 2 customers, 2 store owners, 2 drivers, 1 admin |
| **Cities** | 3 | Cairo, Alexandria, Giza |
| **CityTranslations** | 6 | 3 cities × 2 languages |
| **Categories** | 9 | 3 parent + 6 child categories |
| **CategoryTranslations** | 36 | 9 categories × 2 fields × 2 languages |
| **StoreCategories** | 8 | Pre-seeded via migration (no action needed) |
| **Stores** | 5 | 1 per store category (varied) |
| **StoreTranslations** | 20 | 5 stores × 2 fields × 2 languages |
| **MenuItems** | 25 | 5 items per store |
| **MenuItemTranslations** | 100 | 25 items × 2 fields × 2 languages |
| **MenuItemImages** | 15 | ~60% of items have images |
| **MenuItemOptionGroups** | 50 | 2 per menu item |
| **MenuItemOptionGroupTranslations** | 100 | 50 groups × 1 field × 2 languages |
| **MenuItemOptionValues** | 150 | 3 values per option group |
| **MenuItemOptionValueTranslations** | 300 | 150 values × 1 field × 2 languages |
| **DriverProfiles** | 3 | Assigned across cities |
| **Addresses** | 4 | 2 per customer user |
| **Translations** | 20 | System messages (validation, auth, error, notification) |
| **Total** | **653 entities** |

---

## 1. Users

### Schema
From: `internal/modules/user/models/user.go`

**Key Fields**:
- `Email` (string, UNIQUE, required): Predefined demo emails
- `PasswordHash` (string, required): Hashed "Demo@123"
- `FirstName`, `LastName` (string, required)
- `Role` (UserRole enum: `customer`, `store_owner`, `driver`, `admin`)
- `Status` (UserStatus enum: `active`, `inactive`, `suspended`, `pending`)
- `Language` (string, default: "en"): User's preferred language
- `EmailVerified` (bool, default: false)

### Demo Data

#### User 1: Customer (English)
```json
{
  "email": "demo-customer@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "Ahmed",
  "last_name": "Hassan",
  "role": "customer",
  "status": "active",
  "provider": "local",
  "language": "en",
  "email_verified": true,
  "phone": "+201234567890",
  "phone_verified": true
}
```

#### User 2: Customer (Arabic)
```json
{
  "email": "demo-customer-ar@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "فاطمة",
  "last_name": "علي",
  "role": "customer",
  "status": "active",
  "provider": "local",
  "language": "ar",
  "email_verified": true,
  "phone": "+201234567891",
  "phone_verified": true
}
```

#### User 3: Store Owner 1 (English)
```json
{
  "email": "demo-owner@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "Mohamed",
  "last_name": "Ibrahim",
  "role": "store_owner",
  "status": "active",
  "provider": "local",
  "language": "en",
  "email_verified": true,
  "phone": "+201234567892"
}
```

#### User 4: Store Owner 2 (Arabic)
```json
{
  "email": "demo-owner2@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "سارة",
  "last_name": "محمود",
  "role": "store_owner",
  "status": "active",
  "provider": "local",
  "language": "ar",
  "email_verified": true,
  "phone": "+201234567893"
}
```

#### User 5: Store Owner 3
```json
{
  "email": "demo-owner3@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "Omar",
  "last_name": "Khalil",
  "role": "store_owner",
  "status": "active",
  "provider": "local",
  "language": "en",
  "email_verified": true,
  "phone": "+201234567894"
}
```

#### User 6: Driver 1 (English)
```json
{
  "email": "demo-driver@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "Khaled",
  "last_name": "Samir",
  "role": "driver",
  "status": "active",
  "provider": "local",
  "language": "en",
  "email_verified": true,
  "phone": "+201234567895"
}
```

#### User 7: Driver 2 (Arabic)
```json
{
  "email": "demo-driver2@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "ليلى",
  "last_name": "عبدالله",
  "role": "driver",
  "status": "active",
  "provider": "local",
  "language": "ar",
  "email_verified": true,
  "phone": "+201234567896"
}
```

#### User 8: Admin
```json
{
  "email": "demo-admin@goorder.local",
  "password_hash": "<bcrypt hash of 'Demo@123'>",
  "first_name": "System",
  "last_name": "Admin",
  "role": "admin",
  "status": "active",
  "provider": "local",
  "language": "en",
  "email_verified": true,
  "phone": "+201234567897"
}
```

**Total**: 8 users (updated count)

---

## 2. Cities

### Schema
From: `internal/modules/cities/models/city.go`

**Key Fields**:
- `CountryCode` (string, required): "EG" for Egypt
- `CountryName` (string, required): "Egypt"
- `CurrencyCode` (string, required): "EGP"
- `Latitude`, `Longitude` (float64, required): City center coordinates
- `Status` (bool, default: true): Active status
- `IsDeliveryEnabled` (bool, default: true)
- `BaseDeliveryFee` (float64, default: 0)
- `ServiceFeeRate` (float64, default: 0): Percentage as decimal

### Demo Data

#### City 1: Cairo
```json
{
  "country_code": "EG",
  "country_name": "Egypt",
  "currency_code": "EGP",
  "latitude": 30.0444,
  "longitude": 31.2357,
  "status": true,
  "is_delivery_enabled": true,
  "base_delivery_fee": 10.00,
  "service_fee_rate": 0.05,
  "support_phone": "+20223456789",
  "image_url": "https://via.placeholder.com/600x400?text=Cairo"
}
```

**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Cairo"},
  {"field": "name", "lang": "ar", "value": "القاهرة"}
]
```

#### City 2: Alexandria
```json
{
  "country_code": "EG",
  "country_name": "Egypt",
  "currency_code": "EGP",
  "latitude": 31.2001,
  "longitude": 29.9187,
  "status": true,
  "is_delivery_enabled": true,
  "base_delivery_fee": 15.00,
  "service_fee_rate": 0.05,
  "support_phone": "+20334567890",
  "image_url": "https://via.placeholder.com/600x400?text=Alexandria"
}
```

**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Alexandria"},
  {"field": "name", "lang": "ar", "value": "الإسكندرية"}
]
```

#### City 3: Giza
```json
{
  "country_code": "EG",
  "country_name": "Egypt",
  "currency_code": "EGP",
  "latitude": 30.0131,
  "longitude": 31.2089,
  "status": true,
  "is_delivery_enabled": true,
  "base_delivery_fee": 12.00,
  "service_fee_rate": 0.05,
  "support_phone": "+20223456780",
  "image_url": "https://via.placeholder.com/600x400?text=Giza"
}
```

**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Giza"},
  {"field": "name", "lang": "ar", "value": "الجيزة"}
]
```

**Total**: 3 cities + 6 translations

---

## 3. Categories (Product Categories)

### Schema
From: `internal/modules/categories/models/category.go`

**Key Fields**:
- `ParentID` (*uuid.UUID, nullable): Self-referencing for hierarchy
- `Slug` (string, UNIQUE, required)
- `IsPublished` (bool, default: true)
- `SortOrder` (int, default: 0)

### Demo Data

#### Parent Categories

**Category 1: Food & Beverages**
```json
{
  "parent_id": null,
  "slug": "food-beverages",
  "is_published": true,
  "sort_order": 1,
  "image_url": "https://via.placeholder.com/200x200?text=Food",
  "color": "#FF6B35"
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Food & Beverages"},
  {"field": "name", "lang": "ar", "value": "الطعام والمشروبات"},
  {"field": "description", "lang": "en", "value": "Delicious meals and drinks"},
  {"field": "description", "lang": "ar", "value": "وجبات ومشروبات لذيذة"}
]
```

**Category 2: Groceries & Essentials**
```json
{
  "parent_id": null,
  "slug": "groceries-essentials",
  "is_published": true,
  "sort_order": 2,
  "image_url": "https://via.placeholder.com/200x200?text=Groceries",
  "color": "#4CAF50"
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Groceries & Essentials"},
  {"field": "name", "lang": "ar", "value": "البقالة والأساسيات"},
  {"field": "description", "lang": "en", "value": "Daily essentials and groceries"},
  {"field": "description", "lang": "ar", "value": "الأساسيات اليومية والبقالة"}
]
```

**Category 3: Health & Wellness**
```json
{
  "parent_id": null,
  "slug": "health-wellness",
  "is_published": true,
  "sort_order": 3,
  "image_url": "https://via.placeholder.com/200x200?text=Health",
  "color": "#2196F3"
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Health & Wellness"},
  {"field": "name", "lang": "ar", "value": "الصحة والعافية"},
  {"field": "description", "lang": "en", "value": "Healthcare products and medicines"},
  {"field": "description", "lang": "ar", "value": "المنتجات الصحية والأدوية"}
]
```

#### Child Categories (under Food & Beverages)

**Category 4: Pizza**
```json
{
  "parent_id": "<UUID of Food & Beverages>",
  "slug": "pizza",
  "is_published": true,
  "sort_order": 1
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Pizza"},
  {"field": "name", "lang": "ar", "value": "بيتزا"},
  {"field": "description", "lang": "en", "value": "Fresh pizzas with various toppings"},
  {"field": "description", "lang": "ar", "value": "بيتزا طازجة بإضافات متنوعة"}
]
```

**Category 5: Burgers**
```json
{
  "parent_id": "<UUID of Food & Beverages>",
  "slug": "burgers",
  "is_published": true,
  "sort_order": 2
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Burgers"},
  {"field": "name", "lang": "ar", "value": "برجر"},
  {"field": "description", "lang": "en", "value": "Juicy burgers and sandwiches"},
  {"field": "description", "lang": "ar", "value": "برجر شهي وسندويشات"}
]
```

**Category 6: Desserts**
```json
{
  "parent_id": "<UUID of Food & Beverages>",
  "slug": "desserts",
  "is_published": true,
  "sort_order": 3
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Desserts"},
  {"field": "name", "lang": "ar", "value": "حلويات"},
  {"field": "description", "lang": "en", "value": "Sweet treats and desserts"},
  {"field": "description", "lang": "ar", "value": "حلويات وأطعمة حلوة"}
]
```

#### Child Categories (under Groceries & Essentials)

**Category 7: Fresh Produce**
```json
{
  "parent_id": "<UUID of Groceries & Essentials>",
  "slug": "fresh-produce",
  "is_published": true,
  "sort_order": 1
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Fresh Produce"},
  {"field": "name", "lang": "ar", "value": "المنتجات الطازجة"},
  {"field": "description", "lang": "en", "value": "Fresh fruits and vegetables"},
  {"field": "description", "lang": "ar", "value": "فواكه وخضروات طازجة"}
]
```

**Category 8: Dairy**
```json
{
  "parent_id": "<UUID of Groceries & Essentials>",
  "slug": "dairy",
  "is_published": true,
  "sort_order": 2
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Dairy"},
  {"field": "name", "lang": "ar", "value": "منتجات الألبان"},
  {"field": "description", "lang": "en", "value": "Milk, cheese, and dairy products"},
  {"field": "description", "lang": "ar", "value": "حليب، جبن، ومنتجات الألبان"}
]
```

#### Child Categories (under Health & Wellness)

**Category 9: Medicines**
```json
{
  "parent_id": "<UUID of Health & Wellness>",
  "slug": "medicines",
  "is_published": true,
  "sort_order": 1
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Medicines"},
  {"field": "name", "lang": "ar", "value": "الأدوية"},
  {"field": "description", "lang": "en", "value": "Prescription and over-the-counter medicines"},
  {"field": "description", "lang": "ar", "value": "الأدوية الموصوفة وغير الموصوفة"}
]
```

**Total**: 9 categories + 36 translations

---

## 4. Stores

### Schema
From: `internal/modules/store/models/store.go`

**Key Fields**:
- `OwnerID` (uuid.UUID, UNIQUE, required): One store per owner
- `CategoryID` (uuid.UUID, required): StoreCategory reference
- `CityID` (uuid.UUID, required)
- `Status` (StoreStatus enum: `pending`, `approved`, `rejected`, `suspended`)
- `IsOpen` (bool, default: false)
- `Phone` (string, required)
- `DeliveryFee`, `MinimumOrder` (float64)
- `EstimatedDeliveryTime` (int, minutes)
- `OperatingHours` (JSON)

### Demo Data

#### Store 1: Pizza Paradise (Cairo, Restaurant)
```json
{
  "owner_id": "<UUID of demo-owner@goorder.local>",
  "category_id": "<UUID of StoreCategory 'restaurant'>",
  "city_id": "<UUID of Cairo>",
  "status": "approved",
  "is_open": true,
  "phone": "+20223334444",
  "email": "contact@pizzaparadise.local",
  "address": "15 Tahrir Square, Downtown Cairo",
  "country": "Egypt",
  "latitude": 30.0444,
  "longitude": 31.2357,
  "delivery_fee": 15.00,
  "minimum_order": 50.00,
  "estimated_delivery_time": 30,
  "store_ui_type": "normal",
  "logo_url": "https://via.placeholder.com/200x200?text=Pizza+Paradise",
  "cover_url": "https://via.placeholder.com/800x400?text=Pizza+Paradise+Cover",
  "rating": 4.5,
  "total_reviews": 120,
  "total_orders": 350,
  "is_featured": true,
  "operating_hours": {
    "monday": {"open": "10:00", "close": "23:00", "is_closed": false},
    "tuesday": {"open": "10:00", "close": "23:00", "is_closed": false},
    "wednesday": {"open": "10:00", "close": "23:00", "is_closed": false},
    "thursday": {"open": "10:00", "close": "23:00", "is_closed": false},
    "friday": {"open": "12:00", "close": "01:00", "is_closed": false},
    "saturday": {"open": "10:00", "close": "01:00", "is_closed": false},
    "sunday": {"open": "10:00", "close": "22:00", "is_closed": false}
  }
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Pizza Paradise"},
  {"field": "name", "lang": "ar", "value": "جنة البيتزا"},
  {"field": "description", "lang": "en", "value": "Authentic Italian pizzas with fresh ingredients"},
  {"field": "description", "lang": "ar", "value": "بيتزا إيطالية أصلية بمكونات طازجة"}
]
```

#### Store 2: Quick Bites Cafe (Alexandria, Cafe)
```json
{
  "owner_id": "<UUID of demo-owner2@goorder.local>",
  "category_id": "<UUID of StoreCategory 'cafe'>",
  "city_id": "<UUID of Alexandria>",
  "status": "approved",
  "is_open": true,
  "phone": "+20335556666",
  "address": "22 Corniche Road, Alexandria",
  "country": "Egypt",
  "latitude": 31.2001,
  "longitude": 29.9187,
  "delivery_fee": 20.00,
  "minimum_order": 30.00,
  "estimated_delivery_time": 25,
  "store_ui_type": "quick",
  "logo_url": "https://via.placeholder.com/200x200?text=Quick+Bites",
  "cover_url": "https://via.placeholder.com/800x400?text=Quick+Bites+Cover",
  "rating": 4.2,
  "total_reviews": 85,
  "total_orders": 210,
  "is_featured": false,
  "operating_hours": {
    "monday": {"open": "08:00", "close": "20:00", "is_closed": false},
    "tuesday": {"open": "08:00", "close": "20:00", "is_closed": false},
    "wednesday": {"open": "08:00", "close": "20:00", "is_closed": false},
    "thursday": {"open": "08:00", "close": "20:00", "is_closed": false},
    "friday": {"open": "09:00", "close": "21:00", "is_closed": false},
    "saturday": {"open": "08:00", "close": "21:00", "is_closed": false},
    "sunday": {"open": "09:00", "close": "19:00", "is_closed": false}
  }
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Quick Bites Cafe"},
  {"field": "name", "lang": "ar", "value": "مقهى اللقيمات السريعة"},
  {"field": "description", "lang": "en", "value": "Cozy cafe with sandwiches and coffee"},
  {"field": "description", "lang": "ar", "value": "مقهى مريح مع سندويشات وقهوة"}
]
```

#### Store 3: Fresh Market (Giza, Grocery)
```json
{
  "owner_id": "<UUID of demo-owner3@goorder.local>",
  "category_id": "<UUID of StoreCategory 'grocery'>",
  "city_id": "<UUID of Giza>",
  "status": "approved",
  "is_open": true,
  "phone": "+20226667777",
  "address": "10 Pyramids Road, Giza",
  "country": "Egypt",
  "latitude": 30.0131,
  "longitude": 31.2089,
  "delivery_fee": 10.00,
  "minimum_order": 100.00,
  "estimated_delivery_time": 40,
  "store_ui_type": "normal",
  "logo_url": "https://via.placeholder.com/200x200?text=Fresh+Market",
  "cover_url": "https://via.placeholder.com/800x400?text=Fresh+Market+Cover",
  "rating": 4.7,
  "total_reviews": 200,
  "total_orders": 580,
  "is_featured": true,
  "operating_hours": {
    "monday": {"open": "07:00", "close": "22:00", "is_closed": false},
    "tuesday": {"open": "07:00", "close": "22:00", "is_closed": false},
    "wednesday": {"open": "07:00", "close": "22:00", "is_closed": false},
    "thursday": {"open": "07:00", "close": "22:00", "is_closed": false},
    "friday": {"open": "08:00", "close": "23:00", "is_closed": false},
    "saturday": {"open": "07:00", "close": "23:00", "is_closed": false},
    "sunday": {"open": "08:00", "close": "21:00", "is_closed": false}
  }
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Fresh Market"},
  {"field": "name", "lang": "ar", "value": "السوق الطازج"},
  {"field": "description", "lang": "en", "value": "Fresh groceries and daily essentials"},
  {"field": "description", "lang": "ar", "value": "بقالة طازجة ومستلزمات يومية"}
]
```

#### Store 4: HealthPlus Pharmacy (Cairo, Pharmacy)
```json
{
  "owner_id": "<need 4th owner - create extra owner user>",
  "category_id": "<UUID of StoreCategory 'pharmacy'>",
  "city_id": "<UUID of Cairo>",
  "status": "approved",
  "is_open": true,
  "phone": "+20227778888",
  "address": "5 Heliopolis Avenue, Cairo",
  "country": "Egypt",
  "latitude": 30.0876,
  "longitude": 31.3250,
  "delivery_fee": 5.00,
  "minimum_order": 20.00,
  "estimated_delivery_time": 20,
  "store_ui_type": "normal",
  "logo_url": "https://via.placeholder.com/200x200?text=HealthPlus",
  "cover_url": "https://via.placeholder.com/800x400?text=HealthPlus+Cover",
  "rating": 4.8,
  "total_reviews": 150,
  "total_orders": 420,
  "is_featured": false,
  "operating_hours": {
    "monday": {"open": "08:00", "close": "23:00", "is_closed": false},
    "tuesday": {"open": "08:00", "close": "23:00", "is_closed": false},
    "wednesday": {"open": "08:00", "close": "23:00", "is_closed": false},
    "thursday": {"open": "08:00", "close": "23:00", "is_closed": false},
    "friday": {"open": "09:00", "close": "22:00", "is_closed": false},
    "saturday": {"open": "08:00", "close": "23:00", "is_closed": false},
    "sunday": {"open": "09:00", "close": "22:00", "is_closed": false}
  }
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "HealthPlus Pharmacy"},
  {"field": "name", "lang": "ar", "value": "صيدلية هيلث بلس"},
  {"field": "description", "lang": "en", "value": "Your trusted pharmacy for all health needs"},
  {"field": "description", "lang": "ar", "value": "صيدليتك الموثوقة لجميع احتياجاتك الصحية"}
]
```

#### Store 5: Sweet Delights (Giza, Bakery)
```json
{
  "owner_id": "<need 5th owner - create extra owner user>",
  "category_id": "<UUID of StoreCategory 'bakery'>",
  "city_id": "<UUID of Giza>",
  "status": "approved",
  "is_open": true,
  "phone": "+20228889999",
  "address": "30 Dokki Street, Giza",
  "country": "Egypt",
  "latitude": 30.0389,
  "longitude": 31.2121,
  "delivery_fee": 8.00,
  "minimum_order": 40.00,
  "estimated_delivery_time": 35,
  "store_ui_type": "normal",
  "logo_url": "https://via.placeholder.com/200x200?text=Sweet+Delights",
  "cover_url": "https://via.placeholder.com/800x400?text=Sweet+Delights+Cover",
  "rating": 4.6,
  "total_reviews": 95,
  "total_orders": 280,
  "is_featured": true,
  "operating_hours": {
    "monday": {"open": "06:00", "close": "20:00", "is_closed": false},
    "tuesday": {"open": "06:00", "close": "20:00", "is_closed": false},
    "wednesday": {"open": "06:00", "close": "20:00", "is_closed": false},
    "thursday": {"open": "06:00", "close": "20:00", "is_closed": false},
    "friday": {"open": "07:00", "close": "21:00", "is_closed": false},
    "saturday": {"open": "06:00", "close": "21:00", "is_closed": false},
    "sunday": {"open": "07:00", "close": "19:00", "is_closed": false}
  }
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Sweet Delights Bakery"},
  {"field": "name", "lang": "ar", "value": "مخبز الحلويات الشهية"},
  {"field": "description", "lang": "en", "value": "Freshly baked bread and pastries daily"},
  {"field": "description", "lang": "ar", "value": "خبز ومعجنات طازجة يومياً"}
]
```

**Note**: Need to create 2 additional store owner users (total 5 owners for 5 stores)

**Total**: 5 stores + 20 translations

---

## 5. Menu Items (5 per store = 25 total)

### Schema
From: `internal/modules/menu/models/menu_item.go`

**Key Fields**:
- `StoreID` (uuid.UUID, required)
- `CategoryID` (*uuid.UUID, nullable): Product category
- `BasePrice` (float64, required)
- `CompareAtPrice` (*float64, nullable): Original price (for discounts)
- `IsAvailable`, `IsActive` (bool)
- `SortOrder` (int)

### Demo Data Structure

For each store, create 5 menu items with:
- Bilingual name and description
- Base price
- Category assignment (Pizza → Pizza category, etc.)
- ~60% with primary images
- 2 option groups each (1 required variant, 1 optional add-on)

**Example: Store 1 (Pizza Paradise) - Item 1**
```json
{
  "store_id": "<UUID of Pizza Paradise>",
  "category_id": "<UUID of Pizza category>",
  "base_price": 89.00,
  "compare_at_price": 99.00,
  "is_available": true,
  "is_active": true,
  "sort_order": 1
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Margherita Pizza"},
  {"field": "name", "lang": "ar", "value": "بيتزا مارجريتا"},
  {"field": "description", "lang": "en", "value": "Fresh mozzarella, tomatoes, and basil"},
  {"field": "description", "lang": "ar", "value": "جبن موزاريلا طازج، طماطم، وريحان"}
]
```
**Image**:
```json
{
  "menu_item_id": "<UUID>",
  "url": "https://via.placeholder.com/400x300?text=Margherita+Pizza",
  "is_primary": true,
  "sort_order": 1
}
```

**Remaining menu items** (abbreviated, full data similar):

**Store 1: Pizza Paradise**
1. Margherita Pizza - 89 EGP (بيتزا مارجريتا)
2. Pepperoni Feast - 110 EGP (بيتزا البيبروني)
3. Vegetarian Delight - 95 EGP (بيتزا نباتية)
4. BBQ Chicken - 115 EGP (بيتزا دجاج باربيكيو)
5. Four Cheese - 105 EGP (بيتزا الأجبان الأربعة)

**Store 2: Quick Bites Cafe**
1. Club Sandwich - 45 EGP (ساندويتش كلوب)
2. Cappuccino - 25 EGP (كابتشينو)
3. Caesar Salad - 40 EGP (سلطة سيزر)
4. Croissant - 20 EGP (كرواسون)
5. Fresh Orange Juice - 18 EGP (عصير برتقال طازج)

**Store 3: Fresh Market**
1. Organic Tomatoes (1kg) - 15 EGP (طماطم عضوية)
2. Fresh Milk (1L) - 22 EGP (حليب طازج)
3. Cheddar Cheese (500g) - 60 EGP (جبن شيدر)
4. Whole Wheat Bread - 12 EGP (خبز قمح كامل)
5. Farm Eggs (12 pcs) - 35 EGP (بيض مزرعة)

**Store 4: HealthPlus Pharmacy**
1. Paracetamol 500mg - 25 EGP (باراسيتامول)
2. Vitamin C Tablets - 45 EGP (أقراص فيتامين سي)
3. First Aid Kit - 120 EGP (حقيبة إسعافات أولية)
4. Hand Sanitizer - 30 EGP (معقم اليدين)
5. Digital Thermometer - 85 EGP (ميزان حرارة رقمي)

**Store 5: Sweet Delights Bakery**
1. Chocolate Croissant - 28 EGP (كرواسون بالشوكولاتة)
2. Baklava (250g) - 55 EGP (بقلاوة)
3. Kunafa - 45 EGP (كنافة)
4. Cheese Danish - 22 EGP (دانماركي بالجبنة)
5. Basbousa - 30 EGP (بسبوسة)

**Total**: 25 menu items + 100 translations + ~15 images

---

## 6. Option Groups & Values

### Schema
**MenuItemOptionGroup**: `IsRequired`, `MinSelections`, `MaxSelections`
**MenuItemOptionValue**: `PriceAdjustment`, `IsAvailable`

### Pattern (2 option groups per menu item)

**Option Group 1: Required Variant (e.g., Size)**
```json
{
  "menu_item_id": "<UUID>",
  "is_required": true,
  "min_selections": 1,
  "max_selections": 1,
  "sort_order": 1
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Size"},
  {"field": "name", "lang": "ar", "value": "الحجم"}
]
```

**Option Values (3 per group)**:
```json
[
  {
    "option_group_id": "<UUID>",
    "price_adjustment": -10.00,
    "is_available": true,
    "sort_order": 1,
    "translations": [
      {"field": "name", "lang": "en", "value": "Small"},
      {"field": "name", "lang": "ar", "value": "صغير"}
    ]
  },
  {
    "option_group_id": "<UUID>",
    "price_adjustment": 0.00,
    "is_available": true,
    "sort_order": 2,
    "translations": [
      {"field": "name", "lang": "en", "value": "Medium"},
      {"field": "name", "lang": "ar", "value": "وسط"}
    ]
  },
  {
    "option_group_id": "<UUID>",
    "price_adjustment": 15.00,
    "is_available": true,
    "sort_order": 3,
    "translations": [
      {"field": "name", "lang": "en", "value": "Large"},
      {"field": "name", "lang": "ar", "value": "كبير"}
    ]
  }
]
```

**Option Group 2: Optional Add-ons (e.g., Extras)**
```json
{
  "menu_item_id": "<UUID>",
  "is_required": false,
  "min_selections": 0,
  "max_selections": 3,
  "sort_order": 2
}
```
**Translations**:
```json
[
  {"field": "name", "lang": "en", "value": "Extra Toppings"},
  {"field": "name", "lang": "ar", "value": "إضافات إضافية"}
]
```

**Option Values (3 per group)**:
```json
[
  {
    "option_group_id": "<UUID>",
    "price_adjustment": 8.00,
    "is_available": true,
    "sort_order": 1,
    "translations": [
      {"field": "name", "lang": "en", "value": "Extra Cheese"},
      {"field": "name", "lang": "ar", "value": "جبن إضافي"}
    ]
  },
  {
    "option_group_id": "<UUID>",
    "price_adjustment": 5.00,
    "is_available": true,
    "sort_order": 2,
    "translations": [
      {"field": "name", "lang": "en", "value": "Olives"},
      {"field": "name", "lang": "ar", "value": "زيتون"}
    ]
  },
  {
    "option_group_id": "<UUID>",
    "price_adjustment": 6.00,
    "is_available": true,
    "sort_order": 3,
    "translations": [
      {"field": "name", "lang": "en", "value": "Mushrooms"},
      {"field": "name", "lang": "ar", "value": "مشروم"}
    ]
  }
]
```

**Total**: 50 option groups + 100 group translations + 150 option values + 300 value translations

---

## 7. Driver Profiles

### Schema
From: `internal/modules/driver/models/driver_profile.go`

**Key Fields**:
- `UserID` (uuid.UUID, UNIQUE, required): One-to-one with driver user
- `AssignedCityID` (*uuid.UUID, nullable)
- `AvailabilityStatus` (enum: `online`, `offline`)
- `VehicleType`, `LicensePlate` (*string, nullable)

### Demo Data

#### Driver 1: Khaled (Cairo, Motorcycle)
```json
{
  "user_id": "<UUID of demo-driver@goorder.local>",
  "assigned_city_id": "<UUID of Cairo>",
  "max_concurrent_orders": 3,
  "availability_status": "online",
  "platform_commission": 15.00,
  "vehicle_type": "motorcycle",
  "license_plate": "ABC-1234"
}
```

#### Driver 2: Leila (Alexandria, Car)
```json
{
  "user_id": "<UUID of demo-driver2@goorder.local>",
  "assigned_city_id": "<UUID of Alexandria>",
  "max_concurrent_orders": 5,
  "availability_status": "offline",
  "platform_commission": 12.00,
  "vehicle_type": "car",
  "license_plate": "XYZ-5678"
}
```

#### Driver 3: Extra Driver (Giza, Bicycle) - **need to create this user**
```json
{
  "email": "demo-driver3@goorder.local",
  "first_name": "Youssef",
  "last_name": "Nabil",
  "role": "driver",
  ...
  "driver_profile": {
    "assigned_city_id": "<UUID of Giza>",
    "max_concurrent_orders": 2,
    "availability_status": "online",
    "platform_commission": 18.00,
    "vehicle_type": "bicycle",
    "license_plate": "N/A"
  }
}
```

**Total**: 3 driver profiles

---

## 8. Addresses

### Schema
From: `internal/modules/user/models/address.go`

**Key Fields**:
- `UserID` (uuid.UUID, required)
- `Label`, `AddressLine1`, `City`, `Country` (strings)
- `IsDefault` (bool)

### Demo Data

**Customer 1 (Ahmed Hassan) - Address 1**
```json
{
  "user_id": "<UUID of demo-customer@goorder.local>",
  "label": "Home",
  "address_line1": "12 Nile Street, Apt 3B",
  "address_line2": "Building 5",
  "city": "Cairo",
  "country": "Egypt",
  "postal_code": "11511",
  "latitude": 30.0626,
  "longitude": 31.2497,
  "is_default": true
}
```

**Customer 1 - Address 2**
```json
{
  "user_id": "<UUID of demo-customer@goorder.local>",
  "label": "Work",
  "address_line1": "88 Tahrir Square",
  "city": "Cairo",
  "country": "Egypt",
  "postal_code": "11511",
  "latitude": 30.0444,
  "longitude": 31.2357,
  "is_default": false
}
```

**Customer 2 (Fatima Ali) - Address 1**
```json
{
  "user_id": "<UUID of demo-customer-ar@goorder.local>",
  "label": "Home",
  "address_line1": "25 El Horreya Road",
  "city": "Alexandria",
  "country": "Egypt",
  "postal_code": "21500",
  "latitude": 31.2156,
  "longitude": 29.9553,
  "is_default": true
}
```

**Customer 2 - Address 2**
```json
{
  "user_id": "<UUID of demo-customer-ar@goorder.local>",
  "label": "Office",
  "address_line1": "40 Corniche",
  "city": "Alexandria",
  "country": "Egypt",
  "postal_code": "21500",
  "latitude": 31.2001,
  "longitude": 29.9187,
  "is_default": false
}
```

**Total**: 4 addresses

---

## 9. System Translations

### Schema
From: `internal/modules/i18n/models/translation.go`

**Key Fields**:
- `Key` (string, UNIQUE, required)
- `En`, `Ar` (string, required)
- `Category` (enum: `validation`, `error`, `notification`, `auth`, `general`)

### Demo Data (20 keys)

#### Category: auth (5 keys)
```json
[
  {
    "key": "auth.login.success",
    "en": "Login successful",
    "ar": "تم تسجيل الدخول بنجاح",
    "category": "auth"
  },
  {
    "key": "auth.login.failed",
    "en": "Invalid credentials",
    "ar": "بيانات اعتماد غير صالحة",
    "category": "auth"
  },
  {
    "key": "auth.logout.success",
    "en": "Logged out successfully",
    "ar": "تم تسجيل الخروج بنجاح",
    "category": "auth"
  },
  {
    "key": "auth.token.expired",
    "en": "Session expired, please login again",
    "ar": "انتهت الجلسة، يرجى تسجيل الدخول مرة أخرى",
    "category": "auth"
  },
  {
    "key": "auth.register.success",
    "en": "Account created successfully",
    "ar": "تم إنشاء الحساب بنجاح",
    "category": "auth"
  }
]
```

#### Category: validation (6 keys)
```json
[
  {
    "key": "validation.email.invalid",
    "en": "Invalid email format",
    "ar": "صيغة البريد الإلكتروني غير صالحة",
    "category": "validation"
  },
  {
    "key": "validation.password.min",
    "en": "Password must be at least 8 characters",
    "ar": "يجب أن تكون كلمة المرور 8 أحرف على الأقل",
    "category": "validation"
  },
  {
    "key": "validation.required",
    "en": "This field is required",
    "ar": "هذا الحقل مطلوب",
    "category": "validation"
  },
  {
    "key": "validation.phone.invalid",
    "en": "Invalid phone number",
    "ar": "رقم هاتف غير صالح",
    "category": "validation"
  },
  {
    "key": "validation.min",
    "en": "Value is too short",
    "ar": "القيمة قصيرة جدًا",
    "category": "validation"
  },
  {
    "key": "validation.max",
    "en": "Value is too long",
    "ar": "القيمة طويلة جدًا",
    "category": "validation"
  }
]
```

#### Category: error (5 keys)
```json
[
  {
    "key": "error.server",
    "en": "Internal server error",
    "ar": "خطأ في الخادم الداخلي",
    "category": "error"
  },
  {
    "key": "error.notfound",
    "en": "Resource not found",
    "ar": "المورد غير موجود",
    "category": "error"
  },
  {
    "key": "error.unauthorized",
    "en": "Unauthorized access",
    "ar": "وصول غير مصرح به",
    "category": "error"
  },
  {
    "key": "error.forbidden",
    "en": "Access forbidden",
    "ar": "الوصول ممنوع",
    "category": "error"
  },
  {
    "key": "error.badrequest",
    "en": "Invalid request",
    "ar": "طلب غير صالح",
    "category": "error"
  }
]
```

#### Category: notification (4 keys)
```json
[
  {
    "key": "notification.order.placed",
    "en": "Order placed successfully",
    "ar": "تم تقديم الطلب بنجاح",
    "category": "notification"
  },
  {
    "key": "notification.order.confirmed",
    "en": "Order confirmed",
    "ar": "تم تأكيد الطلب",
    "category": "notification"
  },
  {
    "key": "notification.order.delivered",
    "en": "Order delivered",
    "ar": "تم تسليم الطلب",
    "category": "notification"
  },
  {
    "key": "notification.welcome",
    "en": "Welcome to GoOrder!",
    "ar": "مرحبًا بك في GoOrder!",
    "category": "notification"
  }
]
```

**Total**: 20 system translations

---

## Seeding Order Summary

```
1. Users (8 total: 2 customers, 5 owners, 2 drivers, 1 admin)
2. Cities (3) + CityTranslations (6)
3. Categories (9) + CategoryTranslations (36)
4. Stores (5) + StoreTranslations (20)
5. MenuItems (25) + MenuItemTranslations (100) + MenuItemImages (15)
6. MenuItemOptionGroups (50) + Translations (100)
7. MenuItemOptionValues (150) + Translations (300)
8. DriverProfiles (3)
9. Addresses (4)
10. Translations (20 system messages)
```

**Grand Total**: 653 entities

---

## Validation Checklist

- [ ] All foreign keys reference valid parent entities
- [ ] All required fields are populated
- [ ] Unique constraints are respected (emails, store owner IDs)
- [ ] Enum values match model definitions
- [ ] All translatable entities have BOTH `en` and `ar` translations
- [ ] Passwords are hashed with bcrypt
- [ ] Coordinates are valid (latitude: -90 to 90, longitude: -180 to 180)
- [ ] JSON fields are valid JSON (operating_hours)
- [ ] Store categories match pre-seeded slugs from migration
- [ ] Price values are >= 0
- [ ] At least one store is `approved` and `is_open: true`

---

## Notes

**Additional Users Needed**: 
- 2 more store owners (for stores 4 and 5)
- 1 more driver (for Giza coverage)

**Total User Count**: 8 (updated from initial 7)

**Translation Coverage**: 100% - all entities with translatable fields have complete en/ar translations.

**Image Strategy**: Placeholder URLs from `via.placeholder.com` for universal compatibility.

**Performance**: ~653 entities should seed in <10 seconds with batched inserts.
