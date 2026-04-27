---
title: Store Orders - List
description: API reference for retrieving a paginated list of orders for a specific store.
---

# Store Orders — List

## Overview

Endpoint for store owners and administrators to retrieve a paginated list of orders for a specific store. The orders are returned sorted by creation date (newest first).

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/stores/{store_id}/orders` | List paginated orders for a store |

---

## GET /api/v1/stores/{store_id}/orders

Retrieve a paginated list of orders for the specified store.

### Request

**Authentication:** Required (`store_owner` or `admin` role)

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| `Authorization` | string | Yes | `Bearer <access_token>` |
| `Accept-Language` | string | No | Response language: `en` or `ar` (default: `en`) |

**Path Parameters**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `store_id` | UUID | Yes | Target store's UUID |

**Query Parameters**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `page` | integer | No | `1` | Page number for pagination |
| `page_size` | integer | No | `20` | Items per page (maximum 100) |
| `order_number` | string | No | - | Filter by exact order number |
| `status` | string | No | - | Filter by order status: `pending`, `confirmed`, `preparing`, `ready`, `out_for_delivery`, `delivered`, `cancelled` |
| `payment_status` | string | No | - | Filter by payment status: `pending`, `paid`, `failed`, `refunded` |

### Example Request (cURL)

```bash
curl -X GET "http://localhost:8080/api/v1/stores/f47ac10b-58cc-4372-a567-0e02b2c3d479/orders?page=1&page_size=20&order_number=ORD-12345&status=confirmed&payment_status=paid" \
  -H "Authorization: Bearer <access_token>" \
  -H "Accept-Language: en"
```

### Response (200 OK)

```json
{
  "success": true,
  "message": "Orders retrieved",
  "data": {
    "orders": [
      {
        "id": "e2f7b1d4-89c0-4f51-b8ea-123456789abc",
        "order_number": "ORD-12345",
        "store_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
        "driver_id": "d1c2b3a4-5678-90ab-cdef-1234567890ab",
        "status": "pending",
        "payment_status": "unpaid",
        "payment_method": "cash",
        "total_amount": 150.50,
        "items_count": 3,
        "created_at": "2026-04-25T10:30:00Z",
        "updated_at": "2026-04-25T10:30:00Z"
      }
    ],
    "page": 1,
    "page_size": 20,
    "total_items": 45,
    "total_pages": 3
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `data.orders` | array | List of order objects for the current page |
| `data.orders[].id` | UUID | Unique order identifier |
| `data.orders[].order_number` | string | Human-readable short order reference |
| `data.orders[].store_id` | UUID | Identifier of the store |
| `data.orders[].driver_id` | UUID \| null | Identifier of the assigned driver, if any |
| `data.orders[].status` | string | Order lifecycle status (e.g., `pending`, `confirmed`, `preparing`, `ready`, `out_for_delivery`, `delivered`, `cancelled`) |
| `data.orders[].payment_status` | string | Payment status (e.g., `unpaid`, `paid`, `refunded`) |
| `data.orders[].payment_method` | string | Chosen payment method (e.g., `cash`, `card`) |
| `data.orders[].total_amount` | number | Grand total of the order including fees and discounts |
| `data.orders[].items_count` | integer | Number of distinct menu items in the order |
| `data.orders[].created_at` | datetime | When the order was originally placed |
| `data.orders[].updated_at` | datetime | Last time the order status or details changed |
| `data.page` | integer | Current page number |
| `data.page_size` | integer | Number of items requested per page |
| `data.total_items` | integer | Total number of orders matching the query |
| `data.total_pages` | integer | Total pages available |

### Errors

| Status | Code | Description |
|--------|------|-------------|
| 400 | `BAD_REQUEST` | Invalid `store_id` format |
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 403 | `FORBIDDEN` | Requesting user does not have permission to view this store's orders |
| 500 | `INTERNAL_SERVER_ERROR` | Internal server error |

---

## TypeScript Integration Example

```typescript
interface OrderListResponse {
  id: string;
  order_number: string;
  store_id: string;
  driver_id: string | null;
  status: string;
  payment_status: string;
  payment_method: string;
  total_amount: number;
  items_count: number;
  created_at: string;
  updated_at: string;
}

interface PaginatedOrdersResponse {
  orders: OrderListResponse[];
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
}

async function getStoreOrders(
  accessToken: string,
  storeId: string,
  page: number = 1,
  pageSize: number = 20
): Promise<PaginatedOrdersResponse> {
  const url = new URL(`http://localhost:8080/api/v1/stores/${storeId}/orders`);
  url.searchParams.append('page', page.toString());
  url.searchParams.append('page_size', pageSize.toString());

  const response = await fetch(url.toString(), {
    method: 'GET',
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': 'en',
    },
  });

  const body = await response.json();
  if (!body.success) {
    throw new Error(body.error?.message || 'Failed to fetch orders');
  }

  return body.data;
}
```
