---

# System Requirements Specification: Catalog Bulk Import API

## 1. Objective

Provide a robust, high-performance API endpoint that accepts a normalized catalog payload via multiple CSV files. The system must process core menu items, modifier groups, specific modifier values, and multilingual translations. Additionally, it will dynamically proxy external image URLs directly into the system's S3/R2 storage, writing all final relationships to the database in a single atomic transaction.

## 2. API Contract

- **Endpoint:** `POST /api/v1/stores/{store_id}/catalog/import`
- **Content-Type:** `multipart/form-data`
- **Authentication:** Required
- **Authorization:** **Admin Role Strictly Required.** Requests from Store Owners, Drivers, or Customers must be rejected.

**Expected Form Data Keys:**

- `file_items` (text/csv)
- `file_groups` (text/csv)
- `file_values` (text/csv)
- `file_translations` (text/csv)

**Expected Responses**

- `201 Created`: Import successful. Returns the total count of created entities.
- `400 Bad Request`: Validation failed. Returns a detailed Descriptive Error Payload (see Section 4.6).
- `403 Forbidden`: User does not have Admin privileges.
- `413 Payload Too Large`: CSV file size exceeds the configured server limit.
- `500 Internal Server Error`: Transaction failure, S3 upload failure, or unhandled database exception.

## 3. Data Dictionary & File Schemas

_(The API strictly requires four CSV files utilizing Semantic Handles to establish relationships prior to database insertion.)_

### File 1: `items.csv`

Defines the core structural entity.
| Column Name | Data Type | Requirement | Constraints |
| :--- | :--- | :--- | :--- |
| `handle` | String | Required | Must be unique within the payload. |
| `category_slug` | String | Optional | If provided, must match an existing category slug in the database. |
| `price_base` | Decimal | Required | Must be >= 0. |
| `price_compare_at` | Decimal | Optional | If provided, should be > price_base. |
| `is_active` | Boolean | Required | `true` or `false`. |
| `sort_order` | Integer | Required | Must be >= 0. |
| `image_url` | String | Optional | Must be a valid HTTP/HTTPS URL pointing to an image file. |

### File 2: `modifier_groups.csv`

Defines the containers for options and variants.
| Column Name | Data Type | Requirement | Constraints |
| :--- | :--- | :--- | :--- |
| `handle` | String | Required | Must be unique within the payload. |
| `item_handle` | String | Required | Must match a handle from items.csv. |
| `modifier_type` | Enum | Required | Must be strictly `Variant` or `Option`. |
| `min_select` | Integer | Required | Must be >= 0. |
| `max_select` | Integer | Required | Must be >= min_select. |
| `sort_order` | Integer | Required | Must be >= 0. |

### File 3: `modifier_values.csv`

Defines the specific choices attached to a group.
| Column Name | Data Type | Requirement | Constraints |
| :--- | :--- | :--- | :--- |
| `handle` | String | Required | Must be unique within the payload. |
| `group_handle` | String | Required | Must match a handle from modifier_groups.csv. |
| `price_adjustment`| Decimal | Required | Can be positive, negative, or 0. |
| `is_available` | Boolean | Required | `true` or `false`. |
| `sort_order` | Integer | Required | Must be >= 0. |

### File 4: `translations.csv`

The universal string dictionary for localization.
| Column Name | Data Type | Requirement | Constraints |
| :--- | :--- | :--- | :--- |
| `reference_handle`| String | Required | Must match a handle from Items, Groups, or Values. |
| `lang` | String | Required | Standard ISO code (e.g., `en`, `ar`). |
| `name` | String | Required | Max length: 100 characters. |
| `description` | String | Optional | Max length: 1000 characters. |

## 4. Business Logic & Validation Rules

1.  **Store Scoping & Admin Check:** The system extracts the `{store_id}` from the URI. It must verify the store exists and the requester possesses the `admin` role. All imported items will be scoped to this `store_id`.
2.  **Category Integrity Check:** The system must look up any provided `category_slug` values in the database. If a slug does not exist, the payload is rejected with a descriptive error.
3.  **Handle Resolution:** Validate that all relational handles (`item_handle`, `group_handle`, `reference_handle`) successfully resolve to a primary `handle` defined in the payload.
4.  **Strict Translation Coverage:** The system must group `translations.csv` by `reference_handle`. Every unique handle across Items, Groups, and Values MUST have a corresponding translation row where `lang = 'en'`. Arabic (`ar`) rows are safely accepted but not strictly required.
5.  **Image Processing Sub-Routine:** \* For every `image_url` provided, the backend must download the file into memory.
    - The system uploads this buffer directly to S3/R2.
    - The resulting S3 URL is injected into the payload and saved to `menu_item_images` with `is_primary = true`.
6.  **Descriptive Error Protocol:** If validation fails at any stage _before_ the database transaction begins, the API must return a structured `400 Bad Request` that pinpoints the exact location of the failure(s) to assist the Admin in correcting their CSVs.
    - **Expected Error Schema:**
      ```json
      {
        "code": "import.validation_failed",
        "message": "The import payload contains validation errors.",
        "errors": [
          {
            "file": "items.csv",
            "row": 14,
            "handle": "spicy-chicken-sandwich",
            "issue": "category_slug 'sandwiches-main' does not exist in the database."
          },
          {
            "file": "translations.csv",
            "row": 82,
            "handle": "group-size-01",
            "issue": "Missing required 'en' translation."
          },
          {
            "file": "modifier_values.csv",
            "row": 3,
            "handle": "val-large-01",
            "issue": "group_handle 'invalid-group-handle' does not exist in modifier_groups.csv."
          }
        ]
      }
      ```

## 5. Non-Functional Requirements (NFRs)

- **Transactional Atomicity:** The entire database insertion phase (including items, translations, options, and saving the S3 image URLs) must execute as a single atomic unit. If a database constraint or S3 upload fails, all written records roll back.
- **Image Upload Concurrency:** The backend service should utilize Goroutines for concurrent image downloading/uploading to optimize the I/O bottleneck before opening the database transaction.
- **File Size Limits:** The system must enforce a maximum combined CSV payload limit of 15MB.
