# API Contracts: Admin Driver Assignment

All responses standardise on the format handled by `internal/common/responses`.
Messages are translated using Redis cached language preference or `Accept-Language` headers.

## 1. Admin configures Driver Profile
- **Endpoint**: `PUT /api/v1/admin/drivers/:driverId/profile`
- **Auth**: Required, Role: Admin
- **Request Body**:
  ```json
  {
    "assigned_city_id": "uuid-here",
    "max_concurrent_orders": 3,
    "platform_commission": 15.5,
    "vehicle_type": "motorcycle", // Optional
    "license_plate": "ABC-1234"   // Optional
  }
  ```
- **Response**: `200 OK`
  ```json
  {
    "status": "success",
    "message": "driver_profile_updated_successfully", // Translatable key
    "data": { ... } // Updated profile details
  }
  ```
- **Errors**: `404 Not Found` (If driver role not present on the user or user doesn't exist), `403 Forbidden` (If not admin).

## 2. Driver Toggles Status
- **Endpoint**: `PATCH /api/v1/driver/status`
- **Auth**: Required, Role: Driver
- **Request Body**:
  ```json
  {
    "status": "online" // ENUM: "online", "offline"
  }
  ```
- **Response**: `200 OK`
  ```json
  {
    "status": "success",
    "message": "driver_status_updated",
    "data": { "status": "online" }
  }
  ```
- **Errors**: `400 Bad Request` (Invalid status enum).

## 3. Get User/Driver Profile Payload Extension
- **Endpoint**: `GET /api/v1/profile`
- **Auth**: Required
- **Response Payload Changes**: If the user is a `driver`, the payload eagerly loads `driver_profile`.
  ```json
  {
    "status": "success",
    "message": "profile_fetched",
    "data": {
      "id": "user-uuid",
      "email": "driver@example.com",
      "role": "driver",
      "phone": "+1234567890", // Required
      // NEW FIELD ONLY IF ROLE == 'driver'
      "driver_profile": {
         "assigned_city_id": "city-uuid",
         "max_concurrent_orders": 3,
         "platform_commission": 15.5,
         "availability_status": "online",
         "vehicle_type": "motorcycle",
         "license_plate": "ABC-1234"
      }
    }
  }
  ```
