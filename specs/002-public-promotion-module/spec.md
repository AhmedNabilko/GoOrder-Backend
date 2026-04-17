That is the perfect implementation of the cache-aside pattern. It ensures high performance while maintaining a reliable fallback so the system doesn't break if Redis gets flushed or a key expires.

Here is the finalized **Public API Specification** with that specific caching logic properly integrated.

---

# GoOrder Promotion Module: Public API Specification

## 1. Overview

This specification details the Public-facing API endpoints for the GoOrder Promotion Module. These endpoints are designed for high-traffic, read-only access by customers browsing the application. They enforce strict time-validity and active-status checks, and they utilize a cache-aside Redis strategy to deliver localized promotional data rapidly while falling back to the database when necessary.

**Strict Public Guardrails (Applied to ALL endpoints):**

1.  **Status Check:** Campaigns MUST have `Status == "active"`. `draft` or `inactive` campaigns are entirely invisible.
2.  **Time Check:** The current server time MUST fall strictly between `StartsAt` and `EndsAt`.
3.  **Stock/Usage Check:** If a campaign has a `GlobalLimit`, the `UsedCount` must be strictly less than the `GlobalLimit`.

---

## 2. Data Transfer Objects (DTOs)

### 2.1 Public Response DTOs

**`OfferDetails`**
_This object cleanly encapsulates the exact discount rules for the frontend, returning only the active discounts._
| Field | Type | Description |
| :--- | :--- | :--- |
| `HasItemDiscount` | Boolean | True if `ItemDiscountValue > 0`. |
| `ItemDiscountValue` | Float | The monetary or percentage value. |
| `IsItemDiscountPercentage`| Boolean | Indicates if the item discount is a %. |
| `HasShippingDiscount` | Boolean | True if `ShippingDiscountValue > 0`. |
| `ShippingDiscountValue` | Float | The monetary or percentage value. |
| `IsShippingDiscountPercentage`| Boolean | Indicates if the shipping discount is a %. |

**`PublicCampaignResponse`**
| Field | Type | Description |
| :--- | :--- | :--- |
| `ID` | UUID | Campaign unique identifier. |
| `StoreID` | UUID | The associated store. |
| `Name` | String | Resolved via `?lang=` query param (fallback to `en`). |
| `Description` | String | Resolved via `?lang=` query param (fallback to `en`). |
| `Offer` | Object | The `OfferDetails` DTO containing the exact discount rules. |
| `ItemIDs` | Array[UUID] | List of discounted menu items (if applicable). |
| `Codes` | Array[String]| List of available promo codes (only strings, no usage data). |
| `EndsAt` | DateTime | Displayed for countdown timers on the frontend. |

### 2.2 Request DTOs

**`ValidateCodeRequest`**
| Field | Type | Required | Validation |
| :--- | :--- | :--- | :--- |
| `Code` | String | Yes | Must be a non-empty string. |

---

## 3. Public API Endpoints

### 3.1 List Active Store Campaigns

- **Endpoint:** `GET /public/stores/{store_id}/campaigns`
- **Query Parameters:**
  - `lang` (String): e.g., `en`, `ar`.
  - `page` (Integer), `limit` (Integer).
- **Business Rules:**
  - Filters by the specified `store_id`.
  - Applies the **Strict Public Guardrails** (Active status, within date range).
- **Responses:**
  - `200 OK`: Returns a paginated list of `PublicCampaignResponse`.

### 3.2 Get Campaign Details

- **Endpoint:** `GET /public/campaigns/{id}`
- **Query Parameters:**
  - `lang` (String): e.g., `en`, `ar`.
- **Business Rules:**
  - **Cache-Aside Strategy:** The system first attempts to fetch the campaign details from the Redis cache. If the data does not exist in the cache (cache miss), it will query the database, populate the Redis cache with the new data (applying the standard 5-minute TTL), and then return it.
  - **Validation:** Applies the **Strict Public Guardrails**. If the campaign is expired or inactive, it must return `404 Not Found` (do not expose paused campaigns).
- **Responses:**
  - `200 OK`: Returns the specific `PublicCampaignResponse` including the `OfferDetails` and `ItemIDs`.
  - `404 Not Found`: Campaign does not exist, is inactive, or has expired.

### 3.3 Validate Promo Code

- **Endpoint:** `POST /public/campaigns/validate-code`
- **Request Body:** `ValidateCodeRequest`
- **Business Rules:**
  - Look up the code via the `CodeRepository`.
  - **Validation:** Apply the **Strict Public Guardrails** to the parent campaign.
  - **Code Limit Check:** Ensure the code's specific `UsedCount` is strictly less than its `MaxUses`.
- **Responses:**
  - `200 OK`: Returns the `OfferDetails` object (campaign rules/discounts).
  - `404 Not Found`: Code does not exist.
  - `400 Bad Request`: Code is expired, inactive, or usage limit reached.

### 3.4 Get All Campaigns for an Item

- **Endpoint:** `GET /public/items/{item_id}/campaigns`
- **Query Parameters:**
  - `lang` (String): e.g., `en`, `ar`.
- **Business Rules:**
  - Queries the `CampaignItem` mapping table to find all campaigns associated with the provided `item_id`.
  - Applies the **Strict Public Guardrails** to filter out any inactive/expired campaigns.
  - If `IsCodeBased` is true, extracts and returns the associated codes.
- **Responses:**
  - `200 OK`: Returns an array of `PublicCampaignResponse` (including `Codes` and `OfferDetails`).
  - `404 Not Found`: Item does not exist.

### 3.5 Verify Offer for Specific Item

- **Endpoint:** `GET /public/items/{item_id}/offer`
- **Query Parameters:**
  - `campaign_id` (UUID): Optional.
  - `code` (String): Optional.
  - _(Note: At least one of `campaign_id` or `code` MUST be provided)._
- **Business Rules:**
  - **Lookup:** Resolve the campaign using either the provided `campaign_id` or the `code` string.
  - **Validation:** Apply the **Strict Public Guardrails** (Active status, within dates).
  - **Mapping Check (Critical Guardrail):** The system MUST query the `CampaignItem` table to verify if the specific `item_id` is linked to this resolved campaign.
  - If the item is **not** related to the code or campaign, it MUST return `404 Not Found`.
- **Responses:**
  - `200 OK`: Returns the `OfferDetails` DTO.
  - `404 Not Found`: Item is not linked to the campaign/code, or the campaign is inactive/expired.
  - `400 Bad Request`: Neither `campaign_id` nor `code` was provided.
