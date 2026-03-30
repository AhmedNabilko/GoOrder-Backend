# Toggle Store Featured Status (Admin) Endpoint

## Overview
The toggle featured status endpoint allows an administrator to mark or unmark a store as featured. Featured stores appear first in search results when the `is_featured=true` filter is used and may receive priority placement in store listings. This endpoint can be applied to stores in any status (pending, approved, rejected, suspended), allowing admins to pre-configure featured status before a store goes live.

**Key Features:**
- Admin-only featured status management
- Simple boolean toggle (true/false)
- Works on stores in any status
- Immediate effect on search result ordering
- Dedicated endpoint for featured management (alternative to full store update)

## Endpoint Details

**URL:** `PATCH /api/v1/admin/stores/{id}/featured`

**Content-Type:** `application/json`

**Authorization Required:** Yes (Admin role only)

## Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID (string) | **Yes** | Store UUID to update |

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Content-Type` | **Yes** | `application/json` |
| `Accept-Language` | No | Preferred language for response messages (`en` or `ar`). Default: `en` |

## Request Body

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `is_featured` | boolean | **Yes** | Desired featured state: `true` to mark as featured, `false` to remove featured status |

## Request Examples

### cURL Examples

```bash
# Mark store as featured
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/featured" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "is_featured": true
  }'

# Remove featured status
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/featured" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "is_featured": false
  }'
```

### JavaScript/TypeScript (Axios)

```typescript
interface ToggleFeaturedRequest {
  is_featured: boolean;
}

interface StoreResponse {
  id: string;
  owner_id: string;
  category_id: string;
  category_name: string;
  status: string;
  store_ui_type: string;
  is_open: boolean;
  name: string;
  description: string;
  phone: string;
  email: string | null;
  city_id: string;
  city_name: string;
  address: string;
  state: string | null;
  country: string;
  postal_code: string | null;
  latitude: number | null;
  longitude: number | null;
  delivery_info: {
    fee: number;
    minimum_order: number;
    estimated_delivery_time_minutes: number;
  };
  branding: {
    logo_url: string | null;
    cover_url: string | null;
  };
  stats: {
    rating: number;
    total_reviews: number;
    total_orders: number;
    is_featured: boolean;
  };
  operating_hours: Record<string, { open: string; close: string }> | null;
  created_at: string;
  updated_at: string;
}

async function toggleFeaturedStatus(
  storeId: string,
  isFeatured: boolean,
  accessToken: string
): Promise<StoreResponse> {
  const response = await axios.patch(
    `/api/v1/admin/stores/${storeId}/featured`,
    { is_featured: isFeatured },
    {
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Content-Type': 'application/json',
        'Accept-Language': 'en'
      }
    }
  );
  return response.data.data;
}

// Usage examples
const markAsFeatured = async () => {
  try {
    const updatedStore = await toggleFeaturedStatus(
      '550e8400-e29b-41d4-a716-446655440000',
      true,
      'YOUR_ADMIN_ACCESS_TOKEN'
    );
    console.log('Store marked as featured:', updatedStore);
  } catch (error) {
    console.error('Error marking as featured:', error.response?.data);
  }
};

const removeFeatured = async () => {
  try {
    const updatedStore = await toggleFeaturedStatus(
      '550e8400-e29b-41d4-a716-446655440000',
      false,
      'YOUR_ADMIN_ACCESS_TOKEN'
    );
    console.log('Featured status removed:', updatedStore);
  } catch (error) {
    console.error('Error removing featured status:', error.response?.data);
  }
};
```

### React Component Example

```typescript
import React, { useState } from 'react';
import axios from 'axios';

interface ToggleFeaturedButtonProps {
  storeId: string;
  currentIsFeatured: boolean;
  accessToken: string;
  onSuccess?: (isFeatured: boolean) => void;
}

function ToggleFeaturedButton({ 
  storeId, 
  currentIsFeatured, 
  accessToken,
  onSuccess 
}: ToggleFeaturedButtonProps) {
  const [isFeatured, setIsFeatured] = useState(currentIsFeatured);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  const handleToggle = async () => {
    const newFeaturedState = !isFeatured;
    setLoading(true);
    setError(null);
    setSuccess(false);

    try {
      const response = await axios.patch(
        `/api/v1/admin/stores/${storeId}/featured`,
        { is_featured: newFeaturedState },
        {
          headers: {
            'Authorization': `Bearer ${accessToken}`,
            'Content-Type': 'application/json',
            'Accept-Language': 'en'
          }
        }
      );
      
      setIsFeatured(newFeaturedState);
      setSuccess(true);
      onSuccess?.(newFeaturedState);
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Failed to update featured status');
      // Revert state on error
      setIsFeatured(!newFeaturedState);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="toggle-featured">
      <button
        onClick={handleToggle}
        disabled={loading}
        className={`btn ${isFeatured ? 'btn-warning' : 'btn-outline'}`}
      >
        {loading ? (
          'Updating...'
        ) : isFeatured ? (
          '⭐ Remove Featured'
        ) : (
          '☆ Mark as Featured'
        )}
      </button>

      {error && <div className="error">{error}</div>}
      {success && (
        <div className="success">
          {isFeatured ? 'Store marked as featured!' : 'Featured status removed!'}
        </div>
      )}
    </div>
  );
}

// Usage in store list item
function StoreListItem({ store, accessToken }: { store: any; accessToken: string }) {
  const handleFeaturedSuccess = (isFeatured: boolean) => {
    // Update local state or refetch store list
    console.log(`Store ${isFeatured ? 'now featured' : 'no longer featured'}`);
  };

  return (
    <div className="store-card">
      <div className="store-info">
        <h3>{store.name}</h3>
        <p>{store.description}</p>
        <span className={`status-badge status-${store.status}`}>
          {store.status}
        </span>
        {store.stats.is_featured && (
          <span className="featured-badge">⭐ Featured</span>
        )}
      </div>
      
      <ToggleFeaturedButton
        storeId={store.id}
        currentIsFeatured={store.stats.is_featured}
        accessToken={accessToken}
        onSuccess={handleFeaturedSuccess}
      />
    </div>
  );
}

// Usage in admin stores page with bulk actions
function AdminStoresPage() {
  const [stores, setStores] = useState([]);
  const accessToken = localStorage.getItem('accessToken');

  const handleBulkFeature = async (storeIds: string[], isFeatured: boolean) => {
    const results = await Promise.allSettled(
      storeIds.map(id =>
        axios.patch(
          `/api/v1/admin/stores/${id}/featured`,
          { is_featured: isFeatured },
          {
            headers: {
              'Authorization': `Bearer ${accessToken}`,
              'Content-Type': 'application/json'
            }
          }
        )
      )
    );

    const successCount = results.filter(r => r.status === 'fulfilled').length;
    console.log(`Successfully updated ${successCount}/${storeIds.length} stores`);
    
    // Refetch stores to update UI
    fetchStores();
  };

  return (
    <div>
      <h1>Store Management</h1>
      
      {/* Bulk actions toolbar */}
      <div className="bulk-actions">
        <button onClick={() => handleBulkFeature(selectedStoreIds, true)}>
          ⭐ Mark Selected as Featured
        </button>
        <button onClick={() => handleBulkFeature(selectedStoreIds, false)}>
          ☆ Remove Featured from Selected
        </button>
      </div>

      {/* Store list */}
      <div className="store-list">
        {stores.map(store => (
          <StoreListItem 
            key={store.id} 
            store={store} 
            accessToken={accessToken} 
          />
        ))}
      </div>
    </div>
  );
}

export default AdminStoresPage;
```

### React Hook Example

```typescript
import { useState, useCallback } from 'react';
import axios from 'axios';

interface UseToggleFeaturedOptions {
  storeId: string;
  accessToken: string;
  onSuccess?: (isFeatured: boolean) => void;
  onError?: (error: string) => void;
}

function useToggleFeatured({ 
  storeId, 
  accessToken,
  onSuccess,
  onError 
}: UseToggleFeaturedOptions) {
  const [isFeatured, setIsFeatured] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const toggleFeatured = useCallback(async (newState: boolean) => {
    setLoading(true);
    setError(null);

    try {
      const response = await axios.patch(
        `/api/v1/admin/stores/${storeId}/featured`,
        { is_featured: newState },
        {
          headers: {
            'Authorization': `Bearer ${accessToken}`,
            'Content-Type': 'application/json',
            'Accept-Language': 'en'
          }
        }
      );
      
      setIsFeatured(newState);
      onSuccess?.(newState);
      return response.data.data;
    } catch (err: any) {
      const errorMessage = err.response?.data?.error?.message || 'Failed to update featured status';
      setError(errorMessage);
      onError?.(errorMessage);
      throw err;
    } finally {
      setLoading(false);
    }
  }, [storeId, accessToken, onSuccess, onError]);

  const markAsFeatured = useCallback(() => toggleFeatured(true), [toggleFeatured]);
  const removeFeatured = useCallback(() => toggleFeatured(false), [toggleFeatured]);

  return {
    isFeatured,
    loading,
    error,
    markAsFeatured,
    removeFeatured,
    toggleFeatured,
    clearError: () => setError(null)
  };
}

// Usage example
function StoreCard({ store, accessToken }: { store: any; accessToken: string }) {
  const {
    isFeatured,
    loading,
    error,
    markAsFeatured,
    removeFeatured,
    clearError
  } = useToggleFeatured({
    storeId: store.id,
    accessToken,
    onSuccess: (featured) => console.log(`Featured: ${featured}`),
    onError: (err) => console.error(err)
  });

  // Sync with store data
  React.useEffect(() => {
    setIsFeatured(store.stats.is_featured);
  }, [store.stats.is_featured]);

  return (
    <div className="store-card">
      <h3>{store.name}</h3>
      <p>{store.description}</p>
      
      {isFeatured ? (
        <button onClick={removeFeatured} disabled={loading}>
          {loading ? 'Updating...' : '⭐ Remove Featured'}
        </button>
      ) : (
        <button onClick={markAsFeatured} disabled={loading}>
          {loading ? 'Updating...' : '☆ Mark as Featured'}
        </button>
      )}

      {error && (
        <div className="error">
          {error}
          <button onClick={clearError}>×</button>
        </div>
      )}
    </div>
  );
}
```

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Store featured status updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "owner_id": "660e8400-e29b-41d4-a716-446655440001",
    "category_id": "770e8400-e29b-41d4-a716-446655440002",
    "category_name": "Italian Cuisine",
    "status": "approved",
    "store_ui_type": "normal",
    "is_open": true,
    "name": "Bella Italia",
    "description": "Authentic Italian pasta and pizza delivered fresh to your door",
    "phone": "+201001234567",
    "email": "contact@bellaitalia.com",
    "city_id": "880e8400-e29b-41d4-a716-446655440003",
    "city_name": "Cairo",
    "address": "12 Tahrir Square, Downtown",
    "state": "Cairo Governorate",
    "country": "Egypt",
    "postal_code": "11511",
    "latitude": 30.0444,
    "longitude": 31.2357,
    "delivery_info": {
      "fee": 15.00,
      "minimum_order": 50.00,
      "estimated_delivery_time_minutes": 30
    },
    "branding": {
      "logo_url": "https://cdn.goorder.com/stores/550e8400/logo.jpg",
      "cover_url": "https://cdn.goorder.com/stores/550e8400/cover.jpg"
    },
    "stats": {
      "rating": 0,
      "total_reviews": 0,
      "total_orders": 543,
      "is_featured": true
    },
    "operating_hours": {
      "monday": { "open": "09:00", "close": "22:00" },
      "tuesday": { "open": "09:00", "close": "22:00" },
      "wednesday": { "open": "09:00", "close": "22:00" },
      "thursday": { "open": "09:00", "close": "22:00" },
      "friday": { "open": "14:00", "close": "23:00" },
      "saturday": { "open": "09:00", "close": "23:00" },
      "sunday": { "open": "09:00", "close": "22:00" }
    },
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-30T14:20:00Z"
  }
}
```

### Response Fields

**StoreResponse:** (same as other store endpoints)

The response includes the full store object with the updated `stats.is_featured` field reflecting the new status.

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique store identifier |
| `owner_id` | UUID (string) | Store owner's user ID |
| `category_id` | UUID (string) | Category UUID |
| `category_name` | string | Category name |
| `status` | string | Store status |
| `store_ui_type` | string | UI type |
| `is_open` | boolean | Whether store is currently open |
| `name` | string | Store name |
| `description` | string | Store description |
| `phone` | string | Store phone number |
| `email` | string\|null | Store contact email |
| `city_id` | UUID (string) | City UUID |
| `city_name` | string | City name |
| `address` | string | Physical address |
| `state` | string\|null | State/governorate |
| `country` | string | Country name |
| `postal_code` | string\|null | Postal code |
| `latitude` | number\|null | Latitude |
| `longitude` | number\|null | Longitude |
| `delivery_info` | object | Delivery settings |
| `branding` | object | Branding assets |
| `stats` | object | Statistics (includes `is_featured`) |
| `operating_hours` | object\|null | Operating hours |
| `created_at` | ISO 8601 datetime | Creation timestamp |
| `updated_at` | ISO 8601 datetime | Last update timestamp |

**Key Field:** `stats.is_featured` - This boolean indicates the current featured status after the update.

## Error Responses

### 400 Bad Request - Invalid Request Data

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid request data",
    "details": [
      {
        "field": "is_featured",
        "message": "is_featured is a required field"
      }
    ]
  }
}
```

### 400 Bad Request - Missing is_featured

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "is_featured must be a boolean"
  }
}
```

### 401 Unauthorized - Missing Token

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Missing authentication token"
  }
}
```

### 401 Unauthorized - Invalid Token

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

### 403 Forbidden - Admin Role Required

```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "Admin role required to access this resource"
  }
}
```

### 404 Not Found - Store Not Found

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Store not found"
  }
}
```

### 500 Internal Server Error

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to update store"
  }
}
```

## Important Notes for Frontend Implementation

### 1. Admin-Only Endpoint
This endpoint requires admin role authorization. Ensure the user has proper authentication before attempting to toggle featured status.

### 2. Boolean Required
The `is_featured` field is required and must be a boolean (`true` or `false`). Sending any other value will result in a 400 error.

### 3. Works on Any Store Status
Unlike some admin operations, you can toggle featured status on stores in any state:
- `pending`: Pre-mark pending stores as featured before approval
- `approved`: Mark active stores as featured
- `rejected`: Featured status persists if store is resubmitted
- `suspended`: Featured status can be maintained during suspension

### 4. Search Result Impact
Featured stores appear first in search results when the `is_featured=true` filter is used in:
- `/api/v1/admin/stores` (Admin list)
- `/api/v1/stores` (Public store search)

### 5. UI/UX Recommendations

**Toggle Button Pattern:**
```typescript
// Show current state and allow toggle
<button onClick={() => toggleFeatured(!isFeatured)}>
  {isFeatured ? '⭐ Remove Featured' : '☆ Mark as Featured'}
</button>
```

**Badge Display:**
```typescript
// Show featured badge in store cards
{store.stats.is_featured && (
  <span className="featured-badge">⭐ Featured</span>
)}
```

**Bulk Actions:**
```typescript
// Allow bulk featured status updates for multiple stores
const handleBulkFeature = async (storeIds: string[], isFeatured: boolean) => {
  await Promise.all(
    storeIds.map(id => toggleFeaturedStatus(id, isFeatured, token))
  );
};
```

### 6. Alternative to Full Update
This endpoint is a lightweight alternative to `PUT /api/v1/admin/stores/{id}` when you only need to toggle featured status. Benefits:
- Smaller request payload
- Clearer intent
- Less chance of accidental data modification
- Better for UI toggle buttons

### 7. State Synchronization
After toggling, the response includes the full store object. Use this to:
- Update local state/cache
- Reflect the change immediately in UI
- Verify the `updated_at` timestamp changed

### 8. Optimistic Updates
For better UX, consider optimistic updates:
```typescript
const handleToggle = async () => {
  const previousState = isFeatured;
  setIsFeatured(!isFeatured); // Optimistic update
  
  try {
    await toggleFeaturedStatus(storeId, !isFeatured, token);
  } catch (error) {
    setIsFeatured(previousState); // Revert on error
  }
};
```

### 9. Loading States
Always show loading state during the toggle operation:
```typescript
<button disabled={loading}>
  {loading ? 'Updating...' : isFeatured ? '⭐ Remove Featured' : '☆ Mark as Featured'}
</button>
```

### 10. Error Recovery
If the toggle fails:
- Revert the UI to the previous state
- Display an error message
- Allow retry

### 11. Permission Checks
Before rendering the toggle button:
- Verify user has admin role
- Check if user has permission to manage stores
- Consider hiding the button for unauthorized users

### 12. Keyboard Accessibility
Ensure the toggle button is keyboard accessible:
```typescript
<button
  onClick={handleToggle}
  onKeyDown={(e) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      handleToggle();
    }
  }}
  role="switch"
  aria-checked={isFeatured}
>
  {isFeatured ? 'Remove Featured' : 'Mark as Featured'}
</button>
```

### 13. Screen Reader Support
Add ARIA labels for accessibility:
```typescript
<button
  onClick={handleToggle}
  aria-label={isFeatured ? 'Remove featured status' : 'Mark as featured'}
  aria-pressed={isFeatured}
>
  {isFeatured ? '⭐ Remove Featured' : '☆ Mark as Featured'}
</button>
```

### 14. Confirmation for Removal
Consider adding a confirmation dialog when removing featured status from a store:
```typescript
const handleRemoveFeatured = async () => {
  const confirmed = window.confirm(
    'Are you sure you want to remove featured status from this store?'
  );
  if (confirmed) {
    await toggleFeaturedStatus(storeId, false, token);
  }
};
```

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/stores` | GET | List all stores with filtering (use `is_featured=true` to filter) |
| `/api/v1/admin/stores` | POST | Create a store with owner assignment (Admin) |
| `/api/v1/admin/stores/{id}` | PUT | Update store operational data (includes `is_featured`) |
| `/api/v1/admin/stores/{id}/status` | PATCH | Update store status (Admin) |
| `/api/v1/stores` | GET | List approved stores (Public, supports `is_featured` filter) |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
This endpoint may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.

## Security Considerations

1. **Authentication**: Always use HTTPS in production to protect bearer tokens
2. **Authorization**: Verify admin role before processing requests
3. **Input Validation**: Boolean validation is performed server-side
4. **Audit Logging**: Consider logging featured status changes for compliance
5. **Abuse Prevention**: Rate limiting prevents rapid toggling abuse

## Use Cases

### 1. Manual Featured Management
Admin manually marks high-quality or partner stores as featured through the admin dashboard.

### 2. Promotional Campaigns
Temporarily mark stores as featured during promotional periods or special events.

### 3. Quality Recognition
Reward stores with excellent performance metrics by marking them as featured.

### 4. Pre-Approval Setup
Mark stores as featured during the approval process so they appear prominently once approved.

### 5. Bulk Operations
Select multiple stores and toggle featured status in bulk for efficiency.
