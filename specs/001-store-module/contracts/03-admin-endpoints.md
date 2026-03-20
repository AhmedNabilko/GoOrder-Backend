# Admin Endpoints

**Authentication**: Required (JWT token)  
**Authorization**: `admin` role required  
**Base Path**: `/api/v1/admin/stores`

---

## 1. List All Stores (Admin View)

**Endpoint**: `GET /api/v1/admin/stores`

**Purpose**: Admin view of all stores with filtering by status.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Accept-Language: en
```

**Query Parameters**:

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `status` | string | No | Filter by status: `pending`, `approved`, `rejected`, `suspended`, `all` | `pending` |
| `city` | string | No | Filter by city | `Cairo` |
| `category` | UUID | No | Filter by category ID | `uuid-123` |
| `search` | string | No | Search by store name or owner email | `pizza` |
| `page` | int | No | Page number (default: 1) | `2` |
| `limit` | int | No | Items per page (default: 20, max: 100) | `50` |
| `sort` | string | No | Sort order: `created_at`, `name`, `rating` | `created_at` |
| `order` | string | No | Sort direction: `asc`, `desc` (default: `desc`) | `asc` |

**Request Example**:
```http
GET /api/v1/admin/stores?status=pending&page=1&limit=20&sort=created_at&order=desc
Authorization: Bearer <admin_jwt_token>
Accept: application/json
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Stores retrieved successfully",
  "data": {
    "stores": [
      {
        "id": "uuid-store-1",
        "name": "Pizza Palace",
        "status": "pending",
        "owner": {
          "id": "uuid-owner-1",
          "email": "owner@example.com",
          "first_name": "John",
          "last_name": "Doe"
        },
        "category": {
          "id": "uuid-cat-1",
          "name": "Restaurants",
          "slug": "restaurant"
        },
        "phone": "+201234567890",
        "city": "Cairo",
        "country": "Egypt",
        "rating": 0.0,
        "total_orders": 0,
        "is_open": false,
        "created_at": "2026-03-18T10:00:00Z",
        "updated_at": "2026-03-18T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 5,
      "total_pages": 1
    },
    "summary": {
      "pending": 5,
      "approved": 120,
      "rejected": 8,
      "suspended": 2
    }
  }
}
```

**Error Responses**:

```json
// 401 Unauthorized
{
  "success": false,
  "message": "Authentication required",
  "error": {
    "code": "UNAUTHORIZED"
  }
}

// 403 Forbidden - Not an admin
{
  "success": false,
  "message": "Admin role required",
  "error": {
    "code": "FORBIDDEN"
  }
}
```

**Notes**:
- Returns stores in all statuses (unless filtered)
- Includes soft-deleted stores if `status=all&include_deleted=true`
- Default sort: most recent first (`created_at desc`)
- Summary counts provide status overview

---

## 2. Get Store Details (Admin View)

**Endpoint**: `GET /api/v1/admin/stores/:id`

**Purpose**: Retrieve detailed store information including owner details and audit trail.

**Headers**:
```http
Authorization: Bearer <jwt_token>
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store retrieved successfully",
  "data": {
    "id": "uuid-store",
    "status": "pending",
    "rejection_reason": null,
    "owner": {
      "id": "uuid-owner",
      "email": "owner@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "phone": "+201234567890",
      "role": "store_owner",
      "created_at": "2026-01-10T08:00:00Z"
    },
    "name_en": "Pizza Palace",
    "name_ar": "قصر البيتزا",
    "description_en": "Authentic Italian pizza",
    "description_ar": "بيتزا إيطالية أصيلة",
    "category": {
      "id": "uuid-cat",
      "name": "Restaurants",
      "slug": "restaurant"
    },
    "phone": "+201234567890",
    "email": "contact@pizzapalace.com",
    "address": "123 Main St",
    "city": "Cairo",
    "country": "Egypt",
    "latitude": 30.0500,
    "longitude": 31.2400,
    "delivery_radius_km": 5.0,
    "delivery_fee": 15.0,
    "minimum_order": 50.0,
    "estimated_delivery_time_minutes": 30,
    "operating_hours": {...},
    "logo_url": "https://...",
    "cover_url": "https://...",
    "rating": 0.0,
    "total_reviews": 0,
    "total_orders": 0,
    "is_open": false,
    "is_featured": false,
    "created_at": "2026-03-18T10:00:00Z",
    "updated_at": "2026-03-18T10:00:00Z",
    "deleted_at": null
  }
}
```

**Notes**:
- Includes owner information (not exposed in public endpoints)
- Shows all translation fields (name_en, name_ar, description_en, description_ar)
- Returns stores in any status (including rejected/suspended)

---

## 3. Approve Store

**Endpoint**: `PATCH /api/v1/admin/stores/:id/approve`

**Purpose**: Approve a pending store registration.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body**: None required (empty body or `{}`)

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store approved successfully",
  "data": {
    "id": "uuid-store",
    "status": "approved",
    "approved_at": "2026-03-18T14:00:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Invalid state transition
{
  "success": false,
  "message": "Only pending stores can be approved",
  "error": {
    "code": "INVALID_STATE_TRANSITION",
    "details": {
      "current_status": "rejected"
    }
  }
}

// 404 Not Found
{
  "success": false,
  "message": "Store not found",
  "error": {
    "code": "STORE_NOT_FOUND"
  }
}
```

**Notes**:
- Only stores with `status = 'pending'` can be approved
- State transition: `pending → approved`
- Store appears in public searches immediately
- Owner can now toggle `is_open` flag

---

## 4. Reject Store

**Endpoint**: `PATCH /api/v1/admin/stores/:id/reject`

**Purpose**: Reject a pending store registration with reason.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body**:
```json
{
  "rejection_reason": "Incomplete business information. Please provide valid business license and contact details."
}
```

**Validation Rules**:

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `rejection_reason` | string | Yes | 10-1000 characters |

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store rejected successfully",
  "data": {
    "id": "uuid-store",
    "status": "rejected",
    "rejection_reason": "Incomplete business information. Please provide valid business license and contact details.",
    "rejected_at": "2026-03-18T14:10:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Missing reason
{
  "success": false,
  "message": "Rejection reason is required",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [
      {
        "field": "rejection_reason",
        "message": "Rejection reason must be between 10 and 1000 characters"
      }
    ]
  }
}

// 400 Bad Request - Invalid state
{
  "success": false,
  "message": "Only pending stores can be rejected",
  "error": {
    "code": "INVALID_STATE_TRANSITION",
    "details": {
      "current_status": "approved"
    }
  }
}
```

**Notes**:
- Only stores with `status = 'pending'` can be rejected
- State transition: `pending → rejected`
- Rejection reason stored in database and visible to owner via `GET /api/v1/stores/me`
- Owner can see reason in-app (no email notification in MVP)
- Rejected stores do not appear in public searches

---

## 5. Suspend Store

**Endpoint**: `PATCH /api/v1/admin/stores/:id/suspend`

**Purpose**: Suspend an approved store for policy violations.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body**:
```json
{
  "suspension_reason": "Multiple customer complaints about food safety. Account suspended pending investigation."
}
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store suspended successfully",
  "data": {
    "id": "uuid-store",
    "status": "suspended",
    "rejection_reason": "Multiple customer complaints about food safety. Account suspended pending investigation.",
    "suspended_at": "2026-03-18T15:00:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Invalid state
{
  "success": false,
  "message": "Only approved stores can be suspended",
  "error": {
    "code": "INVALID_STATE_TRANSITION",
    "details": {
      "current_status": "pending"
    }
  }
}
```

**Notes**:
- Only stores with `status = 'approved'` can be suspended
- State transition: `approved → suspended`
- Suspended stores removed from public searches immediately
- Suspension reason stored in `rejection_reason` field (reused for simplicity)
- Owner sees suspension reason via `GET /api/v1/stores/me`

---

## 6. Restore Suspended Store

**Endpoint**: `PATCH /api/v1/admin/stores/:id/restore`

**Purpose**: Restore a suspended store back to approved status.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body**: None required (empty body or `{}`)

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store restored successfully",
  "data": {
    "id": "uuid-store",
    "status": "approved",
    "rejection_reason": null,
    "restored_at": "2026-03-20T10:00:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Invalid state
{
  "success": false,
  "message": "Only suspended stores can be restored",
  "error": {
    "code": "INVALID_STATE_TRANSITION",
    "details": {
      "current_status": "approved"
    }
  }
}
```

**Notes**:
- Only stores with `status = 'suspended'` can be restored
- State transition: `suspended → approved`
- Clears `rejection_reason` field
- Store appears in public searches immediately
- Owner can toggle `is_open` again

---

## 7. Toggle Store Featured Status

**Endpoint**: `PATCH /api/v1/admin/stores/:id/featured`

**Purpose**: Mark or unmark store as featured (for promotional display).

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body**:
```json
{
  "is_featured": true
}
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Featured status updated successfully",
  "data": {
    "id": "uuid-store",
    "is_featured": true,
    "updated_at": "2026-03-18T16:00:00Z"
  }
}
```

**Notes**:
- Can be applied to any approved store
- Featured stores appear first in search results (when `featured=true` filter used)
- Used for promotional purposes or highlighting quality stores

---

## 8. Delete Store (Admin Hard Delete)

**Endpoint**: `DELETE /api/v1/admin/stores/:id`

**Purpose**: Permanently delete a store and all related data (use with caution).

**Headers**:
```http
Authorization: Bearer <jwt_token>
```

**Query Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `confirm` | boolean | Yes | Must be `true` to confirm deletion |

**Request Example**:
```http
DELETE /api/v1/admin/stores/uuid-store?confirm=true
Authorization: Bearer <admin_jwt_token>
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store permanently deleted",
  "data": {
    "id": "uuid-store",
    "deleted_at": "2026-03-18T17:00:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Missing confirmation
{
  "success": false,
  "message": "Deletion must be confirmed with confirm=true parameter",
  "error": {
    "code": "CONFIRMATION_REQUIRED"
  }
}

// 400 Bad Request - Store has orders
{
  "success": false,
  "message": "Cannot delete store with order history",
  "error": {
    "code": "STORE_HAS_ORDERS",
    "details": {
      "total_orders": 150
    }
  }
}
```

**Notes**:
- **Soft delete preferred**: Use store owner's `DELETE /api/v1/stores/:id` for normal deletions
- Hard delete only for spam/test accounts with no order history
- Cascades to `store_translations` table
- S3 images should be manually deleted (not automatic in MVP)
- Requires explicit `confirm=true` parameter to prevent accidental deletions

---

## Authorization Summary

| Endpoint | Method | Role Required | Notes |
|----------|--------|---------------|-------|
| GET /admin/stores | GET | admin | List all stores with filters |
| GET /admin/stores/:id | GET | admin | View any store details |
| PATCH /admin/stores/:id/approve | PATCH | admin | Approve pending store |
| PATCH /admin/stores/:id/reject | PATCH | admin | Reject pending store |
| PATCH /admin/stores/:id/suspend | PATCH | admin | Suspend approved store |
| PATCH /admin/stores/:id/restore | PATCH | admin | Restore suspended store |
| PATCH /admin/stores/:id/featured | PATCH | admin | Toggle featured status |
| DELETE /admin/stores/:id | DELETE | admin | Hard delete (use with caution) |

All admin endpoints protected by:
1. JWT authentication middleware
2. `RequireAdmin()` RBAC middleware
