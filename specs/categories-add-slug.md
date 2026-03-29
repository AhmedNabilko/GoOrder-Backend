# System Requirements Specification: Immutable Category Slugs

## 1. Overview & Business Value

This specification defines the implementation of URL-friendly, unique identifiers (`slugs`) for the Categories module.

- **Primary Objective:** Enhance Search Engine Optimization (SEO) and enable clean, human-readable frontend routing (e.g., `goorder.com/categories/electronics`).
- **Core Principle:** Slugs will be **strictly immutable**. Once a category is created, its slug remains permanently locked to prevent broken URLs, safeguard SEO rankings, and eliminate the need for complex 301-redirect management.

---

## 2. Database Schema & Migration

The system will store the canonical slug directly on the core `categories` table.

### **A. Schema Updates (`categories` table)**

| Column Name | Data Type    | Constraints          | Description                                          |
| :---------- | :----------- | :------------------- | :--------------------------------------------------- |
| `slug`      | VARCHAR(255) | `UNIQUE`, `NOT NULL` | The permanent, URL-safe identifier for the category. |

### **B. Indexing**

| Index Name            | Target Column | Purpose                                                                  |
| :-------------------- | :------------ | :----------------------------------------------------------------------- |
| `idx_categories_slug` | `slug`        | Required to ensure high-performance lookups on the public read endpoint. |

### **C. Safe Migration Strategy**

Because the new column must be `NOT NULL`, the database migration must execute in three distinct phases to accommodate existing data:

1. **Add:** Create the `slug` column as `NULLABLE`.
2. **Populate:** Execute an `UPDATE` statement to generate and insert slugs for all existing records (derived from the English `category_translations` name).
3. **Lock:** Alter the `slug` column to `NOT NULL` and apply the `UNIQUE` constraint.

---

## 3. API Contract & Routing

### **A. Unified Public Read Endpoint**

**Get Category (`GET /api/v1/categories/:identifier`)**

- **Behavior:** This single endpoint handles both UUID and Slug lookups. The system will evaluate the `:identifier` parameter dynamically:
  - If the parameter parses as a valid UUIDv4, the system queries by `id`.
  - If the parameter is a standard string, the system queries by `slug`.
- **Expected Responses:**
  - **200 OK:** Returns the standard `CategoryResponse` DTO.
  - **404 Not Found:** Returned if the identifier does not exist or the category is soft-deleted.

### **B. Admin Write Endpoints**

**1. Create Category (`POST /api/v1/categories`)**

- **Payload Modification:** Accepts an optional `slug` string field in the form data.
- **Validation:** The system must verify the uniqueness of the slug against the database prior to opening the creation transaction.
- **Expected Responses:** \* **201 Created:** Success.
  - **409 Conflict:** Returned if the provided slug already exists in the system.

**2. Update Category (`PUT /api/v1/categories/:id`)**

- **Payload Modification:** None.
- **Behavior:** To enforce immutability, the system must strictly ignore any `slug` data passed in the update payload. The database `UPDATE` operation must exclude the slug column entirely.

---

## 4. Business Rules: Slug Generation

When an Admin creates a new category without manually providing a slug, the system will automatically generate one using the following strict algorithm:

1. **Source Extraction:** Retrieve the English ("en") name from the provided translations array.
2. **Normalization:** Convert all characters to lowercase.
3. **Spacing:** Replace all spaces with hyphens (`-`).
4. **Sanitization:** Strip out all non-alphanumeric characters (excluding hyphens).
5. **Formatting:** Trim any leading or trailing hyphens.
6. **Collision Prevention:** The system must query the database to ensure the generated slug is unique. If a collision is detected, the system will automatically append a short, random alphanumeric hash (e.g., `smartphones-a7x9`) and re-verify uniqueness before insertion.

---
