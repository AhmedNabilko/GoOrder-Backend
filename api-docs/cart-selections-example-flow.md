# Cart Selections Example Flow

Complete API test flow demonstrating the selection-aware cart and ordering system.

## Overview

This guide shows how to use the new selection functionality to:
- Add menu items with **variants** (required selections) and **options** (optional selections)
- View cart items with their selection snapshots
- Place orders while preserving selection history
- Demonstrate that the same menu item can exist multiple times with different selections

---

## Setup: Authentication

All requests require a valid JWT token passed as `Authorization: Bearer <token>`.

```bash
# Register/Login first to get a token
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@example.com",
    "password": "SecurePass123",
    "first_name": "John",
    "last_name": "Doe"
  }'

# Store the returned access token for subsequent requests
TOKEN="<access_token_from_response>"
```

All examples below assume `TOKEN` is set and will use `-H "Authorization: Bearer $TOKEN"`.

---

## Step 1: Get Menu Item Details (View Available Selections)

**Endpoint:** `GET /api/v1/stores/{store_id}/menu/{menu_item_id}`

**Purpose:** Retrieve a menu item to see available variants and options before adding to cart.

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/stores/550e8400-e29b-41d4-a716-446655440001/menu/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Accept-Language: en"
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Menu item loaded",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Deluxe Burger",
    "description": "Premium beef burger with fresh vegetables",
    "price": {
      "base": 45.00,
      "compare_at": 55.00
    },
    "is_available": true,
    "image_url": "https://images.example.com/burger.jpg",
    "category_slug": "burgers",
    "variants": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440010",
        "name": "Size",
        "is_required": true,
        "min_selections": 1,
        "max_selections": 1,
        "sort_order": 1,
        "values": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440020",
            "name": "Small",
            "price_adjustment": 0.00,
            "is_available": true,
            "sort_order": 1
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440021",
            "name": "Large",
            "price_adjustment": 10.00,
            "is_available": true,
            "sort_order": 2
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440022",
            "name": "Extra Large",
            "price_adjustment": 15.00,
            "is_available": true,
            "sort_order": 3
          }
        ]
      }
    ],
    "options": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440030",
        "name": "Add-ons",
        "is_required": false,
        "min_selections": 0,
        "max_selections": 5,
        "sort_order": 1,
        "values": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440040",
            "name": "Extra Cheese",
            "price_adjustment": 3.00,
            "is_available": true,
            "sort_order": 1
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440041",
            "name": "Bacon",
            "price_adjustment": 4.50,
            "is_available": true,
            "sort_order": 2
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440042",
            "name": "Mushrooms",
            "price_adjustment": 2.00,
            "is_available": true,
            "sort_order": 3
          }
        ]
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440031",
        "name": "Sauce",
        "is_required": false,
        "min_selections": 0,
        "max_selections": 2,
        "sort_order": 2,
        "values": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440050",
            "name": "Ketchup",
            "price_adjustment": 0.00,
            "is_available": true,
            "sort_order": 1
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440051",
            "name": "Special Sauce",
            "price_adjustment": 1.00,
            "is_available": true,
            "sort_order": 2
          }
        ]
      }
    ],
    "created_at": "2026-04-30T08:00:00Z",
    "updated_at": "2026-04-30T08:00:00Z"
  }
}
```

**Key Observations:**
- **Variants** (Size): `is_required=true`, `min_selections=1`, `max_selections=1` — must pick exactly one
- **Options** (Add-ons, Sauce): `is_required=false`, max selections vary — pick 0 to max
- Each value has a `price_adjustment` applied to the base price

---

## Step 2a: Add Item to Cart with Selections (Large + 2 Add-ons + Sauce)

**Endpoint:** `POST /api/v1/cart/items`

**Purpose:** Add a menu item to cart specifying variant and option selections.

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 2,
    "variants": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440010",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440021"
        ]
      }
    ],
    "options": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440030",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440040",
          "550e8400-e29b-41d4-a716-446655440041"
        ]
      },
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440031",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440051"
        ]
      }
    ]
  }'
```

**Request Body Breakdown:**
```
Base price:        $45.00
+ Large variant:   +$10.00
+ Extra Cheese:    +$3.00
+ Bacon:           +$4.50
+ Special Sauce:   +$1.00
---
Unit price:        $63.50
Quantity:          2
Line total:        $127.00
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Cart updated",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440100",
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "customer_id": "550e8400-e29b-41d4-a716-446655440110",
    "items": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440200",
        "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
        "quantity": 2,
        "unit_price": 63.50,
        "total_price": 127.00,
        "item_name": "Deluxe Burger",
        "item_details": null,
        "image_url": "https://images.example.com/burger.jpg",
        "selections": {
          "base_price": 45.00,
          "unit_price": 63.50,
          "variants": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440010",
              "name": "Size",
              "is_required": true,
              "min_selections": 1,
              "max_selections": 1,
              "sort_order": 1,
              "price_adjustment": 10.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440021",
                  "name": "Large",
                  "price_adjustment": 10.00
                }
              ]
            }
          ],
          "options": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440030",
              "name": "Add-ons",
              "is_required": false,
              "min_selections": 0,
              "max_selections": 5,
              "sort_order": 1,
              "price_adjustment": 7.50,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440040",
                  "name": "Extra Cheese",
                  "price_adjustment": 3.00
                },
                {
                  "id": "550e8400-e29b-41d4-a716-446655440041",
                  "name": "Bacon",
                  "price_adjustment": 4.50
                }
              ]
            },
            {
              "id": "550e8400-e29b-41d4-a716-446655440031",
              "name": "Sauce",
              "is_required": false,
              "min_selections": 0,
              "max_selections": 2,
              "sort_order": 2,
              "price_adjustment": 1.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440051",
                  "name": "Special Sauce",
                  "price_adjustment": 1.00
                }
              ]
            }
          ]
        },
        "created_at": "2026-04-30T10:15:00Z",
        "updated_at": "2026-04-30T10:15:00Z"
      }
    ],
    "total_quantity": 2,
    "subtotal": 127.00,
    "discount_amount": 0.00,
    "free_shipping": false,
    "delivery_fee": 0.00,
    "tax_amount": 0.00,
    "total_amount": 127.00,
    "applied_promotions": [],
    "created_at": "2026-04-30T10:15:00Z",
    "updated_at": "2026-04-30T10:15:00Z"
  }
}
```

**Response Observations:**
- `selections` contains a **snapshot** of user's choices and resulting price
- `unit_price` is automatically calculated from base + adjustments
- Each variant/option group shows aggregated `price_adjustment`
- Cart now has 1 line item with quantity 2

---

## Step 2b: Add Same Item with DIFFERENT Selections (Small, only Cheese)

**This demonstrates that the same menu item can exist multiple times with different selections!**

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 1,
    "variants": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440010",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440020"
        ]
      }
    ],
    "options": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440030",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440040"
        ]
      }
    ]
  }'
```

**Pricing:**
```
Base price:        $45.00
+ Small variant:   +$0.00
+ Extra Cheese:    +$3.00
(Sauce: omitted)
---
Unit price:        $48.00
Quantity:          1
Line total:        $48.00
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Cart updated",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440100",
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "customer_id": "550e8400-e29b-41d4-a716-446655440110",
    "items": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440200",
        "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
        "quantity": 2,
        "unit_price": 63.50,
        "total_price": 127.00,
        "item_name": "Deluxe Burger",
        "selections": {
          "base_price": 45.00,
          "unit_price": 63.50,
          "variants": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440010",
              "name": "Size",
              "price_adjustment": 10.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440021",
                  "name": "Large",
                  "price_adjustment": 10.00
                }
              ]
            }
          ],
          "options": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440030",
              "name": "Add-ons",
              "price_adjustment": 7.50,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440040",
                  "name": "Extra Cheese",
                  "price_adjustment": 3.00
                },
                {
                  "id": "550e8400-e29b-41d4-a716-446655440041",
                  "name": "Bacon",
                  "price_adjustment": 4.50
                }
              ]
            },
            {
              "id": "550e8400-e29b-41d4-a716-446655440031",
              "name": "Sauce",
              "price_adjustment": 1.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440051",
                  "name": "Special Sauce",
                  "price_adjustment": 1.00
                }
              ]
            }
          ]
        },
        "created_at": "2026-04-30T10:15:00Z",
        "updated_at": "2026-04-30T10:15:00Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440201",
        "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
        "quantity": 1,
        "unit_price": 48.00,
        "total_price": 48.00,
        "item_name": "Deluxe Burger",
        "selections": {
          "base_price": 45.00,
          "unit_price": 48.00,
          "variants": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440010",
              "name": "Size",
              "price_adjustment": 0.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440020",
                  "name": "Small",
                  "price_adjustment": 0.00
                }
              ]
            }
          ],
          "options": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440030",
              "name": "Add-ons",
              "price_adjustment": 3.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440040",
                  "name": "Extra Cheese",
                  "price_adjustment": 3.00
                }
              ]
            }
          ]
        },
        "created_at": "2026-04-30T10:18:00Z",
        "updated_at": "2026-04-30T10:18:00Z"
      }
    ],
    "total_quantity": 3,
    "subtotal": 175.00,
    "discount_amount": 0.00,
    "free_shipping": false,
    "delivery_fee": 0.00,
    "tax_amount": 0.00,
    "total_amount": 175.00,
    "applied_promotions": [],
    "created_at": "2026-04-30T10:15:00Z",
    "updated_at": "2026-04-30T10:18:00Z"
  }
}
```

**Key Point:** Cart now has **2 separate line items** for the same menu item:
- Item 1: Large + 2 add-ons + sauce = $63.50 each (qty 2, total $127.00)
- Item 2: Small + cheese only = $48.00 each (qty 1, total $48.00)
- **Cart total: $175.00**

---

## Step 3: Get Cart (View All Items with Selections)

**Endpoint:** `GET /api/v1/cart`

**Description:** Retrieve the complete cart with all items and their selection snapshots.

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/cart \
  -H "Authorization: Bearer $TOKEN" \
  -H "Accept-Language: en"
```

**Response (200 OK):**
Same as Step 2b response above — shows cart with both burger variants.

---

## Step 4: Place Order (Selections Are Preserved)

**Endpoint:** `POST /api/v1/orders`

**Description:** Create an order from cart. Selection snapshots are automatically copied to order items for permanent history.

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -H "X-Idempotency-Key: unique-key-12345" \
  -d '{
    "address_id": "550e8400-e29b-41d4-a716-446655440300",
    "card_id": "550e8400-e29b-41d4-a716-446655440400",
    "delivery_notes": "Leave at door, ring doorbell twice",
    "payment_method": "card"
  }'
```

**Response (201 Created):**
```json
{
  "success": true,
  "message": "Order placed successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440500",
    "order_number": "ORD202604301015ABC",
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "store_name": "Burger Kingdom",
    "store_logo": "https://images.example.com/logo.png",
    "customer_name": "John Doe",
    "customer_phone": "+1-555-0123",
    "customer_email": "customer@example.com",
    "address_id": "550e8400-e29b-41d4-a716-446655440300",
    "address": "123 Main St, Apt 4B, City, State 12345",
    "driver_id": null,
    "status": "pending",
    "payment_status": "pending",
    "payment_method": "card",
    "items_total": 175.00,
    "delivery_fee": 5.00,
    "tax_amount": 10.50,
    "discount_amount": 0.00,
    "total_amount": 190.50,
    "delivery_notes": "Leave at door, ring doorbell twice",
    "cancelled_at": null,
    "cancel_reason": null,
    "items": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440600",
        "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
        "quantity": 2,
        "unit_price": 63.50,
        "total_price": 127.00,
        "item_name": "Deluxe Burger",
        "item_details": null,
        "image_url": "https://images.example.com/burger.jpg",
        "selections": {
          "base_price": 45.00,
          "unit_price": 63.50,
          "variants": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440010",
              "name": "Size",
              "is_required": true,
              "min_selections": 1,
              "max_selections": 1,
              "sort_order": 1,
              "price_adjustment": 10.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440021",
                  "name": "Large",
                  "price_adjustment": 10.00
                }
              ]
            }
          ],
          "options": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440030",
              "name": "Add-ons",
              "is_required": false,
              "min_selections": 0,
              "max_selections": 5,
              "sort_order": 1,
              "price_adjustment": 7.50,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440040",
                  "name": "Extra Cheese",
                  "price_adjustment": 3.00
                },
                {
                  "id": "550e8400-e29b-41d4-a716-446655440041",
                  "name": "Bacon",
                  "price_adjustment": 4.50
                }
              ]
            },
            {
              "id": "550e8400-e29b-41d4-a716-446655440031",
              "name": "Sauce",
              "is_required": false,
              "min_selections": 0,
              "max_selections": 2,
              "sort_order": 2,
              "price_adjustment": 1.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440051",
                  "name": "Special Sauce",
                  "price_adjustment": 1.00
                }
              ]
            }
          ]
        },
        "created_at": "2026-04-30T10:18:00Z",
        "updated_at": "2026-04-30T10:18:00Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440601",
        "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
        "quantity": 1,
        "unit_price": 48.00,
        "total_price": 48.00,
        "item_name": "Deluxe Burger",
        "item_details": null,
        "image_url": "https://images.example.com/burger.jpg",
        "selections": {
          "base_price": 45.00,
          "unit_price": 48.00,
          "variants": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440010",
              "name": "Size",
              "is_required": true,
              "min_selections": 1,
              "max_selections": 1,
              "sort_order": 1,
              "price_adjustment": 0.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440020",
                  "name": "Small",
                  "price_adjustment": 0.00
                }
              ]
            }
          ],
          "options": [
            {
              "id": "550e8400-e29b-41d4-a716-446655440030",
              "name": "Add-ons",
              "is_required": false,
              "min_selections": 0,
              "max_selections": 5,
              "sort_order": 1,
              "price_adjustment": 3.00,
              "values": [
                {
                  "id": "550e8400-e29b-41d4-a716-446655440040",
                  "name": "Extra Cheese",
                  "price_adjustment": 3.00
                }
              ]
            }
          ]
        },
        "created_at": "2026-04-30T10:18:00Z",
        "updated_at": "2026-04-30T10:18:00Z"
      }
    ],
    "created_at": "2026-04-30T10:20:00Z",
    "updated_at": "2026-04-30T10:20:00Z"
  }
}
```

**Key Observations:**
- Order items preserve the exact `selections` from cart
- Unit prices are **locked in** (63.50 and 48.00)
- Selection snapshots are **immutable historical records**
- If menu prices change later, this order's snapshot remains accurate
- Cart is automatically cleared after successful order placement

---

## Step 5: Retrieve Order Later (View Historical Selections)

**Endpoint:** `GET /api/v1/orders/{order_id}`

**Description:** Retrieve a placed order with full selection history preserved.

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/orders/550e8400-e29b-41d4-a716-446655440500 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Accept-Language: en"
```

**Response (200 OK):**
Identical to Step 4 response — selections are persistent and unchanged.

---

## Error Scenarios

### Scenario 1: Missing Required Variant

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 1,
    "variants": [],
    "options": []
  }'
```

**Response (400 Bad Request):**
```json
{
  "success": false,
  "message": "Validation error",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": "Missing required variant selections for group: Size"
  }
}
```

---

### Scenario 2: Too Many Option Selections

The Add-ons group has `max_selections: 5`, so selecting 6 items fails:

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 1,
    "variants": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440010",
        "value_ids": ["550e8400-e29b-41d4-a716-446655440021"]
      }
    ],
    "options": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440030",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440040",
          "550e8400-e29b-41d4-a716-446655440041",
          "550e8400-e29b-41d4-a716-446655440042",
          "invalid-id-1",
          "invalid-id-2",
          "invalid-id-3"
        ]
      }
    ]
  }'
```

**Response (400 Bad Request):**
```json
{
  "success": false,
  "message": "Validation error",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": "Too many selections for group Add-ons: requested 6, maximum is 5"
  }
}
```

---

### Scenario 3: Multiple Variant Selections (Only 1 Allowed)

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "store_id": "550e8400-e29b-41d4-a716-446655440001",
    "menu_item_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 1,
    "variants": [
      {
        "group_id": "550e8400-e29b-41d4-a716-446655440010",
        "value_ids": [
          "550e8400-e29b-41d4-a716-446655440020",
          "550e8400-e29b-41d4-a716-446655440021"
        ]
      }
    ],
    "options": []
  }'
```

**Response (400 Bad Request):**
```json
{
  "success": false,
  "message": "Validation error",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": "Too many selections for group Size: requested 2, maximum is 1"
  }
}
```

---

### Scenario 4: Unauthorized (No Token)

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/cart
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Unauthorized",
  "error": {
    "code": "UNAUTHORIZED",
    "details": "Missing or invalid authentication token"
  }
}
```

---

## Implementation Notes

### Selection Snapshot Structure

The `selections` object stored in cart and order items contains:

```typescript
{
  base_price: number,           // Menu item's base price
  unit_price: number,           // base_price + sum(adjustments)
  variants: [                   // Required selections snapshot
    {
      id: string,
      name: string,
      is_required: boolean,
      min_selections: number,
      max_selections: number,
      sort_order: number,
      price_adjustment: number, // Sum of selected values' adjustments
      values: [
        {
          id: string,
          name: string,
          price_adjustment: number
        }
      ]
    }
  ],
  options: [                    // Optional selections snapshot
    {
      id: string,
      name: string,
      is_required: boolean,
      min_selections: number,
      max_selections: number,
      sort_order: number,
      price_adjustment: number, // Sum of selected values' adjustments
      values: [
        {
          id: string,
          name: string,
          price_adjustment: number
        }
      ]
    }
  ]
}
```

### Price Calculation

```
Unit Price = Base Price + Σ(variant adjustments) + Σ(option adjustments)
Total Price = Unit Price × Quantity
```

### Selection Key (Internal)

The system creates a SHA256 hash of the normalized selection snapshot to uniquely identify each (menu_item, selections) combination:

```
Hash(sorted_group_id + sorted_value_ids) → selection_key
```

This ensures:
- Same selections in different order produce the same key
- Same menu item with different selections creates separate cart lines
- Cart items are guaranteed unique by (cart_id, menu_item_id, selection_key)

---

## Testing with cURL or Postman

### Import into Postman

1. Copy all request examples above
2. Replace `$TOKEN` with your actual JWT token
3. Replace UUID placeholders with real IDs from your database
4. Replace `localhost:8080` with your backend URL

### Verify with Database

Check the database to see selection snapshots:

```sql
-- View cart items with selections
SELECT id, menu_item_id, selection_key, selection_snapshot 
FROM cart_items 
WHERE cart_id = 'customer-cart-id';

-- View order items with selections
SELECT id, menu_item_id, selection_snapshot 
FROM order_items 
WHERE order_id = 'order-id';
```

---

## Summary

This flow demonstrates:
1. ✅ Fetching menu item structure with variants and options
2. ✅ Adding items with variant (required) and option (optional) selections
3. ✅ Same menu item multiple times with different selections
4. ✅ Automatic unit price calculation from base + adjustments
5. ✅ Selection snapshots persisted in cart and orders
6. ✅ Immutable historical record of customer's exact choices
7. ✅ Proper validation with descriptive error messages
8. ✅ Cart functionality: view, add items, place order
