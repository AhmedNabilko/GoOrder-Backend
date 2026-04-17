# Contract: Public Promotion API

## Base URL
`/api/v1/public`

## Endpoints

### 1. List Active Store Campaigns
Lists all active campaigns for a specific store.
- **URL**: `/stores/{store_id}/campaigns`
- **Method**: `GET`
- **Auth**: None
- **Query Params**:
  - `lang`: Optional (`en`|`ar`, default `en`)
  - `page`: Optional (default `1`)
  - `limit`: Optional (default `20`)
- **Response**: `200 OK`
```json
{
  "status": "success",
  "message": "Campaigns retrieved successfully",
  "data": {
    "data": [
      {
        "id": "...",
        "store_id": "...",
        "name": "...",
        "offer": { ... },
        "ends_at": "..."
      }
    ],
    "total_count": 1,
    "page": 1,
    "limit": 20
  }
}
```

### 2. Get Campaign Details
- **URL**: `/campaigns/{id}`
- **Method**: `GET`
- **Response**: `200 OK` or `404 Not Found`

### 3. Validate Promo Code
- **URL**: `/campaigns/validate-code`
- **Method**: `POST`
- **Body**:
```json
{
  "code": "RAMADAN2026"
}
```
- **Response**: `200 OK` (OfferDetails) or `400 Bad Request`

### 4. Get Campaigns for Item
- **URL**: `/items/{item_id}/campaigns`
- **Method**: `GET`

### 5. Verify Offer for Item
Checks if a campaign or code applies to a specific item.
- **URL**: `/items/{item_id}/offer`
- **Method**: `GET`
- **Query Params**:
  - `campaign_id`: Optional
  - `code`: Optional
  - *(One must be provided)*
