# Admin Analytics Contract

## Endpoint

```
GET /api/v1/admin/analytics
```

## Access

- **Role**: `admin` only
- **Auth**: JWT Bearer token required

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
    "scope": "platform",
    "period": {
      "range_key": "last_7_days",
      "from_date": "2026-04-19T00:00:00Z",
      "to_date": "2026-04-26T00:00:00Z",
      "compare_mode": "none",
      "granularity": "day"
    },
    "summary": {
      "orders": 1250,
      "revenue": 45000.00,
      "customers": 800,
      "stores": 42,
      "cancel_rate": 0.03
    },
    "charts": {
      "revenue_orders": {
        "name": "Revenue & Orders",
        "points": [
          { "label": "2026-04-19", "value": 6200 },
          { "label": "2026-04-20", "value": 7100 }
        ]
      },
      "order_status": {
        "name": "Order Status Breakdown",
        "points": [
          { "label": "completed", "value": 1100 },
          { "label": "cancelled", "value": 150 }
        ]
      },
      "revenue_by_city": {
        "name": "Revenue by City",
        "points": [
          { "label": "Cairo", "value": 25000 },
          { "label": "Alexandria", "value": 12000 }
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
| 403    | `FORBIDDEN`       | Insufficient permissions             |
| 500    | `INTERNAL_SERVER_ERROR` | Internal failure                 |

## Notes

- All date boundaries are UTC half-open intervals.
- No timezone query parameter is accepted; clients must send UTC timestamps.
- The `store_id` field is omitted from platform-scoped responses.
