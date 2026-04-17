# Data Model: Public Promotion API

This document describes the DTOs used for the Public Promotion API. No changes to the core database models are required, except for a repository addition.

## DTOs

### 1. OfferDetails
Encapsulates combined discount rules for simple frontend consumption.

| Field | Type | Description |
| :--- | :--- | :--- |
| `HasItemDiscount` | bool | `true` if item discount value > 0 |
| `ItemDiscountValue` | float64 | Value of item discount |
| `IsItemDiscountPercentage` | bool | Whether item discount is % |
| `HasShippingDiscount` | bool | `true` if shipping discount value > 0 |
| `ShippingDiscountValue` | float64 | Value of shipping discount |
| `IsShippingDiscountPercentage` | bool | Whether shipping discount is % |

### 2. PublicCampaignResponse
Subset of `CampaignResponse` for public disclosure. Sensitive fields like `OwnerID`, `CreatedAt/UpdatedAt`, and `Admin` data are excluded.

| Field | Type | Description |
| :--- | :--- | :--- |
| `ID` | string | UUID |
| `StoreID` | string | UUID |
| `Name` | string | Localized name |
| `Description` | string | Localized description (nullable) |
| `Offer` | OfferDetails | Discount rules |
| `ItemIDs` | []string | Associated item IDs |
| `Codes` | []string | Available codes (strings only) |
| `EndsAt` | time.Time | Expiry time |

### 3. ValidateCodeRequest
| Field | Type | Required | Validation |
| :--- | :--- | :--- | :--- |
| `Code` | string | Yes | `required,min=1` |

## Repository Additions

### ItemRepository
- `GetCampaignsByItemID(ctx context.Context, itemID uuid.UUID) ([]*models.Campaign, error)`
