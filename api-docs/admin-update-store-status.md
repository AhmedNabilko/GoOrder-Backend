# Update Store Status (Admin) Endpoint

## Overview
The update store status endpoint allows an administrator to change a store's status through its lifecycle: from pending to approved, pending to rejected, approved to suspended, or suspended back to approved (restoration). This is a critical admin-only endpoint that controls store visibility and operational state in the platform. The endpoint uses a unified request format with status-specific validation rules.

**Key Features:**
- Admin-only status management
- Unified endpoint for all status transitions
- Status-specific validation (reason required for rejection/suspension)
- Automatic notifications to store owners (if implemented)
- Audit trail for status changes
- Supports approval, rejection, suspension, and restoration

## Endpoint Details

**URL:** `PATCH /api/v1/admin/stores/{id}/status`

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

| Field | Type | Required | Validation | Description |
|-------|------|----------|------------|-------------|
| `status` | string | **Yes** | One of: `approved`, `rejected`, `suspended` | Target status to transition to |
| `reason` | string | Conditional | Min 10, max 500 characters (required for `rejected` and `suspended`) | Reason for the status change. Required for rejection and suspension; optional notes for approval |

## Status Values

| Status | Description | Store Visibility |
|--------|-------------|------------------|
| `pending` | Awaiting admin review and approval | Not visible to customers |
| `approved` | Approved and active on the platform | Visible to customers |
| `rejected` | Rejected by admin (requires resubmission) | Not visible to customers |
| `suspended` | Temporarily suspended (can be restored) | Not visible to customers |

## Status Transition Rules

| Current Status | Allowed Target Status | Reason Required? |
|----------------|----------------------|------------------|
| `pending` | `approved` | No (optional notes) |
| `pending` | `rejected` | **Yes** (min 10 chars) |
| `approved` | `suspended` | **Yes** (min 10 chars) |
| `suspended` | `approved` (restore) | No (optional notes) |
| `rejected` | *(no transitions allowed)* | N/A |

> **Important:** 
> - Stores with `rejected` status cannot be transitioned to another status. The store owner must create a new store submission.
> - To restore a suspended store, use `status: "approved"`.
> - The same endpoint handles both initial approval and restoration of suspended stores.

## Request Examples

### JSON Request Bodies

```json
// Approve a pending store (no reason required)
{ "status": "approved" }

// Approve a pending store with optional notes
{ 
  "status": "approved",
  "reason": "All documents verified and compliant. Welcome to the platform!"
}

// Approve/restore a suspended store
{ "status": "approved" }

// Reject a pending store (reason required)
{ 
  "status": "rejected", 
  "reason": "Incomplete documentation submitted. Please resubmit with a valid trade license and tax registration certificate."
}

// Suspend an approved store (reason required)
{ 
  "status": "suspended", 
  "reason": "Multiple customer complaints received regarding order fulfillment delays. Store suspended pending review."
}
```

### cURL Examples

```bash
# Approve a pending store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/status" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "status": "approved"
  }'

# Approve with optional notes
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/status" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "status": "approved",
    "reason": "All documents verified. Welcome to the platform!"
  }'

# Reject a pending store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/status" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "status": "rejected",
    "reason": "Incomplete documentation. Please resubmit with valid trade license and tax registration."
  }'

# Suspend an approved store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/status" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "status": "suspended",
    "reason": "Multiple customer complaints regarding order fulfillment. Suspended pending review."
  }'

# Restore a suspended store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000/status" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "status": "approved"
  }'
```

### JavaScript/TypeScript (Axios)

```typescript
type StoreStatus = 'pending' | 'approved' | 'rejected' | 'suspended';

interface UpdateStoreStatusRequest {
  status: 'approved' | 'rejected' | 'suspended';
  reason?: string; // Required for 'rejected' and 'suspended', optional for 'approved'
}

interface StoreResponse {
  id: string;
  owner_id: string;
  category_id: string;
  category_name: string;
  status: StoreStatus;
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

async function updateStoreStatus(
  storeId: string,
  status: UpdateStoreStatusRequest['status'],
  reason?: string,
  accessToken?: string
): Promise<StoreResponse> {
  const response = await axios.patch(
    `/api/v1/admin/stores/${storeId}/status`,
    { status, reason },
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
const approveStore = async () => {
  try {
    const updatedStore = await updateStoreStatus(
      '550e8400-e29b-41d4-a716-446655440000',
      'approved',
      undefined, // No reason required for approval
      'YOUR_ADMIN_ACCESS_TOKEN'
    );
    console.log('Store approved:', updatedStore);
  } catch (error) {
    console.error('Error approving store:', error.response?.data);
  }
};

const rejectStore = async () => {
  try {
    const updatedStore = await updateStoreStatus(
      '550e8400-e29b-41d4-a716-446655440000',
      'rejected',
      'Incomplete documentation. Please resubmit with valid trade license.',
      'YOUR_ADMIN_ACCESS_TOKEN'
    );
    console.log('Store rejected:', updatedStore);
  } catch (error) {
    console.error('Error rejecting store:', error.response?.data);
  }
};

const suspendStore = async () => {
  try {
    const updatedStore = await updateStoreStatus(
      '550e8400-e29b-41d4-a716-446655440000',
      'suspended',
      'Multiple customer complaints. Suspended pending review.',
      'YOUR_ADMIN_ACCESS_TOKEN'
    );
    console.log('Store suspended:', updatedStore);
  } catch (error) {
    console.error('Error suspending store:', error.response?.data);
  }
};

const restoreSuspendedStore = async () => {
  try {
    const updatedStore = await updateStoreStatus(
      '550e8400-e29b-41d4-a716-446655440000',
      'approved',
      undefined,
      'YOUR_ADMIN_ACCESS_TOKEN'
    );
    console.log('Store restored:', updatedStore);
  } catch (error) {
    console.error('Error restoring store:', error.response?.data);
  }
};
```

### React Component Example

```typescript
import React, { useState } from 'react';
import axios from 'axios';

type StoreStatus = 'pending' | 'approved' | 'rejected' | 'suspended';

interface StoreStatusActionsProps {
  storeId: string;
  currentStatus: StoreStatus;
  accessToken: string;
  onSuccess?: (newStatus: StoreStatus) => void;
}

function StoreStatusActions({ 
  storeId, 
  currentStatus, 
  accessToken,
  onSuccess 
}: StoreStatusActionsProps) {
  const [action, setAction] = useState<'approve' | 'reject' | 'suspend' | 'restore' | null>(null);
  const [reason, setReason] = useState('');
  const [showModal, setShowModal] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleAction = (actionType: 'approve' | 'reject' | 'suspend' | 'restore') => {
    setAction(actionType);
    
    // Show modal for actions requiring reason
    if (actionType === 'reject' || actionType === 'suspend') {
      setShowModal(true);
      setReason('');
    } else {
      // Confirm approval/restoration without reason
      const confirmed = window.confirm(
        actionType === 'approve' 
          ? 'Are you sure you want to approve this store?'
          : 'Are you sure you want to restore this store?'
      );
      if (confirmed) {
        executeAction(actionType, '');
      }
    }
  };

  const executeAction = async (actionType: 'approve' | 'reject' | 'suspend' | 'restore', reasonText: string) => {
    setLoading(true);
    setError(null);

    const statusMap = {
      approve: 'approved',
      reject: 'rejected',
      suspend: 'suspended',
      restore: 'approved'
    };

    try {
      const response = await axios.patch(
        `/api/v1/admin/stores/${storeId}/status`,
        { 
          status: statusMap[actionType],
          reason: reasonText || undefined
        },
        {
          headers: {
            'Authorization': `Bearer ${accessToken}`,
            'Content-Type': 'application/json',
            'Accept-Language': 'en'
          }
        }
      );
      
      setShowModal(false);
      setAction(null);
      onSuccess?.(response.data.data.status);
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Failed to update store status');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmitReason = () => {
    if (reason.length < 10) {
      setError('Reason must be at least 10 characters');
      return;
    }
    if (action) {
      executeAction(action, reason);
    }
  };

  const getActionButton = () => {
    switch (currentStatus) {
      case 'pending':
        return (
          <div className="status-actions">
            <button 
              className="btn btn-success"
              onClick={() => handleAction('approve')}
              disabled={loading}
            >
              {loading && action === 'approve' ? 'Approving...' : '✓ Approve'}
            </button>
            <button 
              className="btn btn-danger"
              onClick={() => handleAction('reject')}
              disabled={loading}
            >
              {loading && action === 'reject' ? 'Rejecting...' : '✗ Reject'}
            </button>
          </div>
        );
      
      case 'approved':
        return (
          <button 
            className="btn btn-warning"
            onClick={() => handleAction('suspend')}
            disabled={loading}
          >
            {loading && action === 'suspend' ? 'Suspending...' : '⚠ Suspend'}
          </button>
        );
      
      case 'suspended':
        return (
          <button 
            className="btn btn-success"
            onClick={() => handleAction('restore')}
            disabled={loading}
          >
            {loading && action === 'restore' ? 'Restoring...' : '✓ Restore'}
          </button>
        );
      
      case 'rejected':
        return (
          <span className="status-rejected">
            Rejected - Owner must resubmit
          </span>
        );
      
      default:
        return null;
    }
  };

  return (
    <div className="store-status-actions">
      <div className="current-status">
        <span className={`status-badge status-${currentStatus}`}>
          {currentStatus.charAt(0).toUpperCase() + currentStatus.slice(1)}
        </span>
      </div>

      {getActionButton()}

      {/* Reason Modal */}
      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>
              {action === 'reject' ? 'Reject Store' : 'Suspend Store'}
            </h3>
            
            <div className="modal-body">
              <label htmlFor="reason">
                Reason (required, min 10 characters)*
              </label>
              <textarea
                id="reason"
                value={reason}
                onChange={(e) => {
                  setReason(e.target.value);
                  setError(null);
                }}
                placeholder={
                  action === 'reject'
                    ? 'Explain why the store is being rejected...'
                    : 'Explain why the store is being suspended...'
                }
                rows={5}
                autoFocus
              />
              <div className="char-count">
                {reason.length} / 500 characters
              </div>

              {error && <div className="error">{error}</div>}
            </div>

            <div className="modal-actions">
              <button 
                className="btn btn-secondary"
                onClick={() => setShowModal(false)}
                disabled={loading}
              >
                Cancel
              </button>
              <button 
                className={`btn ${action === 'reject' ? 'btn-danger' : 'btn-warning'}`}
                onClick={handleSubmitReason}
                disabled={loading || reason.length < 10}
              >
                {loading ? 'Processing...' : action === 'reject' ? 'Reject Store' : 'Suspend Store'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// Usage in admin store list
function AdminStoreList() {
  const [stores, setStores] = useState([]);
  const accessToken = localStorage.getItem('accessToken');

  const handleStatusSuccess = (storeId: string, newStatus: StoreStatus) => {
    // Update local state
    setStores(prevStores => 
      prevStores.map(store => 
        store.id === storeId 
          ? { ...store, status: newStatus }
          : store
      )
    );
  };

  return (
    <div className="admin-store-list">
      <h1>Store Management</h1>
      
      <table>
        <thead>
          <tr>
            <th>Store Name</th>
            <th>Owner</th>
            <th>Status</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {stores.map(store => (
            <tr key={store.id}>
              <td>{store.name}</td>
              <td>{store.owner_email}</td>
              <td>
                <span className={`status-badge status-${store.status}`}>
                  {store.status}
                </span>
              </td>
              <td>
                <StoreStatusActions
                  storeId={store.id}
                  currentStatus={store.status}
                  accessToken={accessToken}
                  onSuccess={(newStatus) => handleStatusSuccess(store.id, newStatus)}
                />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export default AdminStoreList;
```

### React Hook Example

```typescript
import { useState, useCallback } from 'react';
import axios from 'axios';

type StoreStatus = 'pending' | 'approved' | 'rejected' | 'suspended';

interface UseStoreStatusOptions {
  storeId: string;
  accessToken: string;
  onSuccess?: (newStatus: StoreStatus) => void;
  onError?: (error: string) => void;
}

function useStoreStatus({ 
  storeId, 
  accessToken,
  onSuccess,
  onError 
}: UseStoreStatusOptions) {
  const [currentStatus, setCurrentStatus] = useState<StoreStatus>('pending');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const updateStatus = useCallback(async (
    status: 'approved' | 'rejected' | 'suspended',
    reason?: string
  ) => {
    setLoading(true);
    setError(null);

    try {
      const response = await axios.patch(
        `/api/v1/admin/stores/${storeId}/status`,
        { status, reason },
        {
          headers: {
            'Authorization': `Bearer ${accessToken}`,
            'Content-Type': 'application/json',
            'Accept-Language': 'en'
          }
        }
      );
      
      const newStatus = response.data.data.status;
      setCurrentStatus(newStatus);
      onSuccess?.(newStatus);
      return response.data.data;
    } catch (err: any) {
      const errorMessage = err.response?.data?.error?.message || 'Failed to update store status';
      setError(errorMessage);
      onError?.(errorMessage);
      throw err;
    } finally {
      setLoading(false);
    }
  }, [storeId, accessToken, onSuccess, onError]);

  const approve = useCallback((reason?: string) => 
    updateStatus('approved', reason), [updateStatus]);
  
  const reject = useCallback((reason: string) => 
    updateStatus('rejected', reason), [updateStatus]);
  
  const suspend = useCallback((reason: string) => 
    updateStatus('suspended', reason), [updateStatus]);
  
  const restore = useCallback((reason?: string) => 
    updateStatus('approved', reason), [updateStatus]);

  const canTransitionTo = useCallback((targetStatus: StoreStatus): boolean => {
    switch (currentStatus) {
      case 'pending':
        return targetStatus === 'approved' || targetStatus === 'rejected';
      case 'approved':
        return targetStatus === 'suspended';
      case 'suspended':
        return targetStatus === 'approved';
      case 'rejected':
        return false; // No transitions allowed from rejected
      default:
        return false;
    }
  }, [currentStatus]);

  return {
    currentStatus,
    loading,
    error,
    approve,
    reject,
    suspend,
    restore,
    updateStatus,
    canTransitionTo,
    clearError: () => setError(null),
    setStatus: setCurrentStatus // For syncing with external data
  };
}

// Usage example
function StoreCard({ store, accessToken }: { store: any; accessToken: string }) {
  const {
    currentStatus,
    loading,
    error,
    approve,
    reject,
    suspend,
    restore,
    canTransitionTo,
    clearError
  } = useStoreStatus({
    storeId: store.id,
    accessToken,
    onSuccess: (status) => console.log(`Status changed to: ${status}`),
    onError: (err) => console.error(err)
  });

  // Sync with prop changes
  React.useEffect(() => {
    setCurrentStatus(store.status);
  }, [store.status]);

  return (
    <div className="store-card">
      <h3>{store.name}</h3>
      <p>Status: <span className={`status-${currentStatus}`}>{currentStatus}</span></p>
      
      <div className="actions">
        {canTransitionTo('approved') && (
          <button onClick={() => approve()} disabled={loading}>
            {loading ? 'Processing...' : 'Approve'}
          </button>
        )}
        
        {canTransitionTo('rejected') && (
          <button onClick={() => reject('Reason required')}>
            Reject
          </button>
        )}
        
        {canTransitionTo('suspended') && (
          <button onClick={() => suspend('Reason required')}>
            Suspend
          </button>
        )}
        
        {canTransitionTo('approved') && currentStatus === 'suspended' && (
          <button onClick={() => restore()} disabled={loading}>
            {loading ? 'Processing...' : 'Restore'}
          </button>
        )}
      </div>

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
  "message": "Store status updated successfully",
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

The response includes the full store object with the updated `status` field reflecting the new status.

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique store identifier |
| `owner_id` | UUID (string) | Store owner's user ID |
| `category_id` | UUID (string) | Category UUID |
| `category_name` | string | Category name |
| `status` | string | **Updated** store status (`pending`, `approved`, `rejected`, or `suspended`) |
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
| `stats` | object | Statistics |
| `operating_hours` | object\|null | Operating hours |
| `created_at` | ISO 8601 datetime | Creation timestamp |
| `updated_at` | ISO 8601 datetime | **Updated** timestamp |

**Key Fields:**
- `status`: The new status after the transition
- `updated_at`: Timestamp of the status change

## Error Responses

### 400 Bad Request - Invalid Status Value

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid status value",
    "details": [
      {
        "field": "status",
        "message": "status must be one of: approved, rejected, suspended"
      }
    ]
  }
}
```

### 400 Bad Request - Missing Reason for Rejection

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "reason is required for rejection"
  }
}
```

### 400 Bad Request - Missing Reason for Suspension

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "reason is required for suspension"
  }
}
```

### 400 Bad Request - Reason Too Short

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Validation failed",
    "details": [
      {
        "field": "reason",
        "message": "reason must be at least 10 characters"
      }
    ]
  }
}
```

### 400 Bad Request - Invalid Status Transition

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid status transition from rejected"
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
    "message": "Failed to update store status"
  }
}
```

## Important Notes for Frontend Implementation

### 1. Admin-Only Endpoint
This endpoint requires admin role authorization. Ensure the user has proper authentication before attempting to update store status.

### 2. Status Transition Rules
Enforce transition rules in your UI to prevent invalid requests:

```typescript
const allowedTransitions: Record<StoreStatus, StoreStatus[]> = {
  pending: ['approved', 'rejected'],
  approved: ['suspended'],
  suspended: ['approved'], // Restore
  rejected: [] // No transitions allowed
};

function canTransition(current: StoreStatus, target: StoreStatus): boolean {
  return allowedTransitions[current].includes(target);
}
```

### 3. Reason Validation
- **Required for:** `rejected` and `suspended`
- **Minimum length:** 10 characters
- **Maximum length:** 500 characters
- **Optional for:** `approved` (can be used for welcome notes)

### 4. UI/UX Best Practices

**Status Badge Colors:**
```css
.status-pending { background-color: #fbbf24; color: #78350f; }   /* Yellow */
.status-approved { background-color: #22c55e; color: #14532d; }  /* Green */
.status-rejected { background-color: #ef4444; color: #7f1d1d; }  /* Red */
.status-suspended { background-color: #6b7280; color: #1f2937; } /* Gray */
```

**Action Buttons:**
- Approve: Green button with checkmark icon
- Reject: Red button with X icon
- Suspend: Orange/Yellow button with warning icon
- Restore: Green button with refresh/restore icon

**Confirmation Dialogs:**
- Always confirm destructive actions (reject, suspend)
- Show the reason in the confirmation dialog
- Allow admins to review before final submission

### 5. Reason Input Modal
For actions requiring a reason, use a modal dialog:

```typescript
function ReasonModal({ action, onSubmit, onCancel }) {
  const [reason, setReason] = useState('');
  
  return (
    <Modal>
      <h3>{action === 'reject' ? 'Reject Store' : 'Suspend Store'}</h3>
      <textarea
        value={reason}
        onChange={(e) => setReason(e.target.value)}
        placeholder="Enter reason (min 10 characters)..."
        rows={5}
      />
      <div>{reason.length} / 500 characters</div>
      <button onClick={() => onSubmit(reason)} disabled={reason.length < 10}>
        Confirm
      </button>
      <button onClick={onCancel}>Cancel</button>
    </Modal>
  );
}
```

### 6. Store Owner Notification
After status changes, consider:
- Sending email notifications to store owners
- Push notifications if mobile app exists
- In-app notifications/messages

### 7. Audit Trail
Log all status changes for compliance:
- Who made the change (admin ID)
- When the change was made
- Previous status → New status
- Reason provided

### 8. Rejected Stores
Stores with `rejected` status:
- Cannot be transitioned to another status
- Store owner must create a new store submission
- Consider showing rejection reason to the owner

### 9. Suspended Stores
Stores with `suspended` status:
- Can be restored to `approved` status
- Existing orders may need to be handled
- Consider showing suspension reason to the owner

### 10. Approved Stores
Stores with `approved` status:
- Visible to customers in search results
- Can receive and fulfill orders
- Can be suspended if issues arise

### 11. Pending Stores
Stores with `pending` status:
- Awaiting admin review
- Not visible to customers
- Can be approved or rejected

### 12. Bulk Status Updates
For efficiency, consider bulk operations:

```typescript
const bulkApprove = async (storeIds: string[]) => {
  const results = await Promise.allSettled(
    storeIds.map(id => updateStoreStatus(id, 'approved', undefined, token))
  );
  const successCount = results.filter(r => r.status === 'fulfilled').length;
  console.log(`Approved ${successCount}/${storeIds.length} stores`);
};
```

### 13. Status Filter in Admin Dashboard
Provide quick filters for different statuses:

```typescript
function StatusTabs({ currentStatus, onStatusChange, counts }) {
  return (
    <div className="status-tabs">
      <button onClick={() => onStatusChange('all')}>
        All ({counts.total})
      </button>
      <button onClick={() => onStatusChange('pending')}>
        Pending ({counts.pending})
      </button>
      <button onClick={() => onStatusChange('approved')}>
        Approved ({counts.approved})
      </button>
      <button onClick={() => onStatusChange('rejected')}>
        Rejected ({counts.rejected})
      </button>
      <button onClick={() => onStatusChange('suspended')}>
        Suspended ({counts.suspended})
      </button>
    </div>
  );
}
```

### 14. Keyboard Accessibility
Ensure action buttons are keyboard accessible:

```typescript
<button
  onClick={handleApprove}
  onKeyDown={(e) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      handleApprove();
    }
  }}
  role="button"
  tabIndex={0}
>
  Approve
</button>
```

### 15. Screen Reader Support
Add ARIA labels for accessibility:

```typescript
<button
  onClick={handleApprove}
  aria-label={`Approve store: ${store.name}`}
  aria-pressed={false}
>
  Approve
</button>
```

### 16. Loading States
Always show loading state during status updates:

```typescript
<button disabled={loading}>
  {loading ? (
    <>
      <Spinner /> Processing...
    </>
  ) : (
    'Approve'
  )}
</button>
```

### 17. Error Recovery
If the status update fails:
- Display the error message clearly
- Allow retry without re-entering the reason
- Log the error for debugging

### 18. Concurrent Modifications
If multiple admins might update the same store:
- Consider optimistic locking with `updated_at` timestamp
- Show a warning if the store was modified by another admin
- Allow force update or refresh

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/stores` | GET | List all stores with filtering by status |
| `/api/v1/admin/stores` | POST | Create a store with owner assignment (Admin) |
| `/api/v1/admin/stores/{id}` | PUT | Update store operational data (Admin) |
| `/api/v1/admin/stores/{id}/featured` | PATCH | Toggle store featured status (Admin) |
| `/api/v1/stores/{id}` | GET | Get store details (Public - approved stores only) |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
This endpoint may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.

## Security Considerations

1. **Authentication**: Always use HTTPS in production to protect bearer tokens
2. **Authorization**: Verify admin role before processing requests
3. **Input Validation**: All inputs are validated server-side including reason length
4. **Audit Logging**: Log all status changes with admin ID, timestamp, and reason
5. **Notification Security**: Secure notification endpoints to prevent information leakage
6. **Abuse Prevention**: Rate limiting prevents rapid status toggling

## Workflow Examples

### Store Approval Workflow

```
1. Store owner submits store → Status: pending
2. Admin reviews store details
3. Admin approves store → Status: approved
4. System sends approval notification
5. Store becomes visible to customers
```

### Store Rejection Workflow

```
1. Store owner submits store → Status: pending
2. Admin reviews store details
3. Admin finds issues → enters rejection reason
4. Admin rejects store → Status: rejected
5. System sends rejection notification with reason
6. Store owner must create new submission
```

### Store Suspension Workflow

```
1. Store is active → Status: approved
2. Customer complaints received
3. Admin investigates issues
4. Admin enters suspension reason
5. Admin suspends store → Status: suspended
6. System sends suspension notification
7. Store hidden from customers
```

### Store Restoration Workflow

```
1. Store is suspended → Status: suspended
2. Store owner resolves issues
3. Admin verifies resolution
4. Admin restores store → Status: approved
5. System sends restoration notification
6. Store visible to customers again
```
