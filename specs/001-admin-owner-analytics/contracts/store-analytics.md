# Store Analytics Contract

## Endpoint

```
GET /api/v1/stores/:store_id/analytics
```

## Access

- **Roles**: `store_owner` (own store only), `admin` (any store)
- **Auth**: JWT Bearer token required

## Path Parameters

| Parameter   | Type   | Required | Description                  |
|-------------|--------|----------|------------------------------|
| `store_id`  | string | Yes      | UUID of the target store     |

## Query Parameters

| Parameter     | Type   | Required | Description                                                    |
|---------------|--------|----------|----------------------------------------------------------------|
| `range_key`   | string | No       | Preset range: `today`, `yesterday`, `last_7_days`, `last_30_days`, `this_month`, `last_month`, `custom` |
| `from_date`   | string | No       | Start of custom range in RFC 3339 (UTC). Required when `range_key=custom`. |
| `to_date`     | string | No       | End of custom range in RFC 3339 (UTC). Required when `range_key=custom`. |
| `compare_mode`| string | No       | Comparison strategy: `previous_period`, `previous_year`, `none`. Default: `none`. |
| `granularity` | string | No       | Chart aggregation: `day`, `week`, `month`. Default: `day`. |

## Response

```json
{
  "success": true,
  "message": "Analytics retrieved",
  "data": {
    "scope": "store",
    "store_id": "660e8400-e29b-41d4-a716-446655440001",
    "period": {
      "range_key": "last_7_days",
      "from_date": "2026-04-19T00:00:00Z",
      "to_date": "2026-04-26T00:00:00Z",
      "compare_mode": "none",
      "granularity": "day"
    },
    "summary": {
      "orders": 320,
      "revenue": 12000.00,
      "customers": 210,
      "cancel_rate": 0.02
    },
    "charts": {
      "revenue_orders": {
        "name": "Revenue & Orders",
        "points": [
          { "label": "2026-04-19", "value": 1800 },
          { "label": "2026-04-20", "value": 2100 }
        ]
      },
      "top_menu_items": {
        "name": "Top Menu Items",
        "points": [
          { "label": "Chicken Shawarma", "value": 85 },
          { "label": "Falafel Wrap", "value": 62 }
        ]
      },
      "peak_hours": {
        "name": "Peak Hours",
        "points": [
          { "label": "12:00", "value": 45 },
          { "label": "19:00", "value": 52 }
        ]
      }
    }
  }
}
```

## Error Responses

| Status | Code              | Description                          |
|--------|-------------------|--------------------------------------|
| 400    | `BAD_REQUEST`     | Invalid date range or parameters     |
| 401    | `UNAUTHORIZED`    | Missing or invalid JWT token         |
| 403    | `FORBIDDEN`       | Store owner requesting another store |
| 404    | `NOT_FOUND`       | Store does not exist                 |
| 500    | `INTERNAL_SERVER_ERROR` | Internal failure                 |

## Notes

- All date boundaries are UTC half-open intervals.
- No timezone query parameter is accepted; clients must send UTC timestamps.
- Store owners may only access analytics for stores they own.
- Administrators may access analytics for any store by providing the store ID.
- Suspended stores return a clear error indicating analytics are unavailable.
