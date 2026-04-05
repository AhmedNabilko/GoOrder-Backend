# GoOrder Backend - Sprint Plan (Part 3)

## Sprints 11-21 Continuation

---

### Sprint 11: Driver Module - Profile & Availability (Week 11)

#### Goals
- Driver registration and document submission
- Driver profile management
- Online/offline status management
- Location tracking
- Admin approval workflow

#### Database Schema

```sql
-- Migration: 000011_create_driver_tables.up.sql

CREATE TABLE drivers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vehicle_type VARCHAR(50) NOT NULL, -- bike, motorcycle, car
    vehicle_number VARCHAR(50) NOT NULL,
    vehicle_make VARCHAR(100),
    vehicle_model VARCHAR(100),
    vehicle_color VARCHAR(50),
    license_number VARCHAR(100) NOT NULL,
    license_expiry DATE,
    license_image_url TEXT,
    id_proof_url TEXT,
    profile_photo_url TEXT,
    status VARCHAR(50) DEFAULT 'pending', -- pending, approved, rejected, suspended
    rejection_reason TEXT,
    is_online BOOLEAN DEFAULT FALSE,
    current_latitude DECIMAL(10, 8),
    current_longitude DECIMAL(11, 8),
    last_location_update TIMESTAMP,
    rating DECIMAL(2, 1) DEFAULT 0.0,
    total_reviews INT DEFAULT 0,
    total_deliveries INT DEFAULT 0,
    completed_deliveries INT DEFAULT 0,
    cancelled_deliveries INT DEFAULT 0,
    acceptance_rate DECIMAL(5, 2) DEFAULT 100.0, -- percentage
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE driver_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    document_type VARCHAR(50) NOT NULL, -- license, id_proof, vehicle_registration, insurance
    document_url TEXT NOT NULL,
    document_number VARCHAR(100),
    expiry_date DATE,
    verification_status VARCHAR(50) DEFAULT 'pending', -- pending, verified, rejected
    verified_at TIMESTAMP,
    verified_by UUID REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE driver_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    speed DECIMAL(5, 2), -- km/h
    heading DECIMAL(5, 2), -- degrees
    accuracy DECIMAL(5, 2), -- meters
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_drivers_user_id ON drivers(user_id);
CREATE INDEX idx_drivers_status ON drivers(status);
CREATE INDEX idx_drivers_is_online ON drivers(is_online);
CREATE INDEX idx_drivers_location ON drivers(current_latitude, current_longitude);
CREATE INDEX idx_driver_documents_driver_id ON driver_documents(driver_id);
CREATE INDEX idx_driver_locations_driver_id ON driver_locations(driver_id);
CREATE INDEX idx_driver_locations_created_at ON driver_locations(created_at);
```

#### Tasks

1. **Driver Models**
   ```go
   // internal/modules/delivery/models/driver.go
   type Driver struct {
       ID                   uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
       UserID               uuid.UUID  `gorm:"not null;uniqueIndex" json:"user_id"`
       VehicleType          string     `gorm:"not null" json:"vehicle_type"`
       VehicleNumber        string     `gorm:"not null" json:"vehicle_number"`
       VehicleMake          *string    `json:"vehicle_make,omitempty"`
       VehicleModel         *string    `json:"vehicle_model,omitempty"`
       VehicleColor         *string    `json:"vehicle_color,omitempty"`
       LicenseNumber        string     `gorm:"not null" json:"license_number"`
       LicenseExpiry        *time.Time `json:"license_expiry,omitempty"`
       LicenseImageURL      *string    `json:"license_image_url,omitempty"`
       IDProofURL           *string    `json:"id_proof_url,omitempty"`
       ProfilePhotoURL      *string    `json:"profile_photo_url,omitempty"`
       Status               string     `gorm:"default:pending;index" json:"status"`
       RejectionReason      *string    `json:"rejection_reason,omitempty"`
       IsOnline             bool       `gorm:"default:false;index" json:"is_online"`
       CurrentLatitude      *float64   `gorm:"index:idx_drivers_location" json:"current_latitude,omitempty"`
       CurrentLongitude     *float64   `gorm:"index:idx_drivers_location" json:"current_longitude,omitempty"`
       LastLocationUpdate   *time.Time `json:"last_location_update,omitempty"`
       Rating               float64    `gorm:"default:0.0" json:"rating"`
       TotalReviews         int        `gorm:"default:0" json:"total_reviews"`
       TotalDeliveries      int        `gorm:"default:0" json:"total_deliveries"`
       CompletedDeliveries  int        `gorm:"default:0" json:"completed_deliveries"`
       CancelledDeliveries  int        `gorm:"default:0" json:"cancelled_deliveries"`
       AcceptanceRate       float64    `gorm:"default:100.0" json:"acceptance_rate"`
       CreatedAt            time.Time  `json:"created_at"`
       UpdatedAt            time.Time  `json:"updated_at"`
       
       User      User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
       Documents []DriverDocument  `gorm:"foreignKey:DriverID" json:"documents,omitempty"`
   }
   
   type DriverDocument struct {
       ID                 uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
       DriverID           uuid.UUID  `gorm:"not null;index" json:"driver_id"`
       DocumentType       string     `gorm:"not null" json:"document_type"`
       DocumentURL        string     `gorm:"not null" json:"document_url"`
       DocumentNumber     *string    `json:"document_number,omitempty"`
       ExpiryDate         *time.Time `json:"expiry_date,omitempty"`
       VerificationStatus string     `gorm:"default:pending" json:"verification_status"`
       VerifiedAt         *time.Time `json:"verified_at,omitempty"`
       VerifiedBy         *uuid.UUID `json:"verified_by,omitempty"`
       Notes              *string    `json:"notes,omitempty"`
       CreatedAt          time.Time  `json:"created_at"`
       UpdatedAt          time.Time  `json:"updated_at"`
   }
   
   type DriverLocation struct {
       ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
       DriverID  uuid.UUID `gorm:"not null;index" json:"driver_id"`
       Latitude  float64   `gorm:"not null" json:"latitude"`
       Longitude float64   `gorm:"not null" json:"longitude"`
       Speed     *float64  `json:"speed,omitempty"`
       Heading   *float64  `json:"heading,omitempty"`
       Accuracy  *float64  `json:"accuracy,omitempty"`
       CreatedAt time.Time `gorm:"index" json:"created_at"`
   }
   ```

2. **Driver DTOs**
   ```go
   // internal/modules/delivery/dto/driver.go
   type RegisterDriverRequest struct {
       VehicleType   string `json:"vehicle_type" validate:"required,oneof=bike motorcycle car"`
       VehicleNumber string `json:"vehicle_number" validate:"required"`
       VehicleMake   string `json:"vehicle_make"`
       VehicleModel  string `json:"vehicle_model"`
       VehicleColor  string `json:"vehicle_color"`
       LicenseNumber string `json:"license_number" validate:"required"`
       LicenseExpiry string `json:"license_expiry" validate:"required"` // YYYY-MM-DD
   }
   
   type UpdateDriverProfileRequest struct {
       VehicleType   string `json:"vehicle_type" validate:"omitempty,oneof=bike motorcycle car"`
       VehicleNumber string `json:"vehicle_number"`
       VehicleMake   string `json:"vehicle_make"`
       VehicleModel  string `json:"vehicle_model"`
       VehicleColor  string `json:"vehicle_color"`
   }
   
   type UpdateLocationRequest struct {
       Latitude  float64  `json:"latitude" validate:"required,latitude"`
       Longitude float64  `json:"longitude" validate:"required,longitude"`
       Speed     *float64 `json:"speed"`
       Heading   *float64 `json:"heading"`
       Accuracy  *float64 `json:"accuracy"`
   }
   
   type DriverResponse struct {
       ID                  uuid.UUID           `json:"id"`
       User                UserBasicInfo       `json:"user"`
       VehicleType         string              `json:"vehicle_type"`
       VehicleNumber       string              `json:"vehicle_number"`
       VehicleMake         *string             `json:"vehicle_make,omitempty"`
       VehicleModel        *string             `json:"vehicle_model,omitempty"`
       VehicleColor        *string             `json:"vehicle_color,omitempty"`
       Status              string              `json:"status"`
       IsOnline            bool                `json:"is_online"`
       Rating              float64             `json:"rating"`
       TotalReviews        int                 `json:"total_reviews"`
       TotalDeliveries     int                 `json:"total_deliveries"`
       CompletedDeliveries int                 `json:"completed_deliveries"`
       AcceptanceRate      float64             `json:"acceptance_rate"`
       ProfilePhotoURL     *string             `json:"profile_photo_url,omitempty"`
       CreatedAt           time.Time           `json:"created_at"`
   }
   
   type DriverDetailResponse struct {
       DriverResponse
       LicenseNumber       string              `json:"license_number"`
       LicenseExpiry       *time.Time          `json:"license_expiry,omitempty"`
       Documents           []DocumentResponse  `json:"documents,omitempty"`
       CurrentLocation     *LocationInfo       `json:"current_location,omitempty"`
       LastLocationUpdate  *time.Time          `json:"last_location_update,omitempty"`
   }
   
   type LocationInfo struct {
       Latitude  float64 `json:"latitude"`
       Longitude float64 `json:"longitude"`
   }
   ```

3. **Driver Repository**
   ```go
   // internal/modules/delivery/repository/driver_repository.go
   type DriverRepository interface {
       CreateDriver(driver *models.Driver) error
       GetDriverByID(id uuid.UUID) (*models.Driver, error)
       GetDriverByUserID(userID uuid.UUID) (*models.Driver, error)
       UpdateDriver(driver *models.Driver) error
       UpdateDriverStatus(driverID uuid.UUID, status string) error
       SetOnlineStatus(driverID uuid.UUID, isOnline bool) error
       UpdateLocation(driverID uuid.UUID, lat, lng float64) error
       GetOnlineDrivers() ([]*models.Driver, error)
       GetNearbyDrivers(lat, lng, radiusKM float64) ([]*models.Driver, error)
       
       // Documents
       CreateDocument(doc *models.DriverDocument) error
       GetDriverDocuments(driverID uuid.UUID) ([]*models.DriverDocument, error)
       UpdateDocument(doc *models.DriverDocument) error
       
       // Location history
       SaveLocationHistory(location *models.DriverLocation) error
       GetLocationHistory(driverID uuid.UUID, since time.Time) ([]*models.DriverLocation, error)
   }
   ```

4. **Driver Service**
   ```go
   // internal/modules/delivery/services/driver_service.go
   type DriverService interface {
       RegisterDriver(userID uuid.UUID, req *dto.RegisterDriverRequest) (*dto.DriverResponse, error)
       GetDriverProfile(userID uuid.UUID) (*dto.DriverDetailResponse, error)
       UpdateProfile(userID uuid.UUID, req *dto.UpdateDriverProfileRequest) (*dto.DriverResponse, error)
       UploadDocument(userID uuid.UUID, docType string, file multipart.File, filename string) error
       UploadProfilePhoto(userID uuid.UUID, file multipart.File, filename string) (*dto.DriverResponse, error)
       
       SetOnlineStatus(userID uuid.UUID, isOnline bool) error
       UpdateLocation(userID uuid.UUID, req *dto.UpdateLocationRequest) error
       GetCurrentLocation(driverID uuid.UUID) (*dto.LocationInfo, error)
   }
   ```

5. **Driver Registration Logic**
   ```go
   // internal/modules/delivery/services/register_driver.go
   func (s *DriverService) RegisterDriver(userID uuid.UUID, req *dto.RegisterDriverRequest) (*dto.DriverResponse, error) {
       // Check if user already registered as driver
       existing, _ := s.repo.GetDriverByUserID(userID)
       if existing != nil {
           return nil, errors.New("user already registered as driver")
       }
       
       // Parse license expiry
       expiryDate, err := time.Parse("2006-01-02", req.LicenseExpiry)
       if err != nil {
           return nil, errors.New("invalid license expiry date")
       }
       
       // Check if license is expired
       if expiryDate.Before(time.Now()) {
           return nil, errors.New("license has expired")
       }
       
       // Create driver
       driver := &models.Driver{
           UserID:        userID,
           VehicleType:   req.VehicleType,
           VehicleNumber: req.VehicleNumber,
           VehicleMake:   &req.VehicleMake,
           VehicleModel:  &req.VehicleModel,
           VehicleColor:  &req.VehicleColor,
           LicenseNumber: req.LicenseNumber,
           LicenseExpiry: &expiryDate,
           Status:        "pending",
           IsOnline:      false,
       }
       
       err = s.repo.CreateDriver(driver)
       if err != nil {
           return nil, err
       }
       
       // Update user role
       s.userRepo.UpdateUserRole(userID, "driver")
       
       // Send notification to admin for approval
       s.notificationService.NotifyAdmins("New driver registration", fmt.Sprintf("Driver %s requires approval", driver.ID))
       
       return s.buildDriverResponse(driver), nil
   }
   ```

6. **Location Update Logic**
   ```go
   // internal/modules/delivery/services/location.go
   func (s *DriverService) UpdateLocation(userID uuid.UUID, req *dto.UpdateLocationRequest) error {
       driver, err := s.repo.GetDriverByUserID(userID)
       if err != nil {
           return err
       }
       
       // Check if driver is online
       if !driver.IsOnline {
           return errors.New("driver is offline")
       }
       
       // Update current location
       err = s.repo.UpdateLocation(driver.ID, req.Latitude, req.Longitude)
       if err != nil {
           return err
       }
       
       // Save location history
       s.repo.SaveLocationHistory(&models.DriverLocation{
           DriverID:  driver.ID,
           Latitude:  req.Latitude,
           Longitude: req.Longitude,
           Speed:     req.Speed,
           Heading:   req.Heading,
           Accuracy:  req.Accuracy,
       })
       
       // Update active delivery location (if any)
       // s.deliveryService.UpdateDriverLocationForActiveDelivery(driver.ID, req.Latitude, req.Longitude)
       
       return nil
   }
   
   func (s *DriverService) SetOnlineStatus(userID uuid.UUID, isOnline bool) error {
       driver, err := s.repo.GetDriverByUserID(userID)
       if err != nil {
           return err
       }
       
       // Check if driver is approved
       if driver.Status != "approved" {
           return errors.New("driver is not approved")
       }
       
       // Check if documents are valid
       if isOnline {
           valid, err := s.validateDocuments(driver.ID)
           if err != nil || !valid {
               return errors.New("driver documents are not valid or expired")
           }
       }
       
       err = s.repo.SetOnlineStatus(driver.ID, isOnline)
       if err != nil {
           return err
       }
       
       return nil
   }
   
   func (s *DriverService) validateDocuments(driverID uuid.UUID) (bool, error) {
       driver, _ := s.repo.GetDriverByID(driverID)
       
       // Check license expiry
       if driver.LicenseExpiry != nil && driver.LicenseExpiry.Before(time.Now()) {
           return false, nil
       }
       
       // Check documents
       docs, _ := s.repo.GetDriverDocuments(driverID)
       requiredDocs := []string{"license", "id_proof", "vehicle_registration"}
       
       docMap := make(map[string]bool)
       for _, doc := range docs {
           if doc.VerificationStatus == "verified" {
               docMap[doc.DocumentType] = true
           }
       }
       
       for _, required := range requiredDocs {
           if !docMap[required] {
               return false, nil
           }
       }
       
       return true, nil
   }
   ```

7. **Driver Handlers**
   ```go
   // internal/modules/delivery/handlers/driver_handler.go
   func (h *DriverHandler) RegisterDriver(c *fiber.Ctx) error
   func (h *DriverHandler) GetProfile(c *fiber.Ctx) error
   func (h *DriverHandler) UpdateProfile(c *fiber.Ctx) error
   func (h *DriverHandler) UploadDocument(c *fiber.Ctx) error
   func (h *DriverHandler) UploadProfilePhoto(c *fiber.Ctx) error
   func (h *DriverHandler) SetOnlineStatus(c *fiber.Ctx) error
   func (h *DriverHandler) UpdateLocation(c *fiber.Ctx) error
   func (h *DriverHandler) GetCurrentLocation(c *fiber.Ctx) error
   ```

8. **Routes Setup**
   ```go
   // internal/modules/delivery/routes.go
   func SetupDriverRoutes(app *fiber.App, handler *handlers.DriverHandler, authMiddleware fiber.Handler) {
       drivers := app.Group("/api/v1/drivers", authMiddleware)
       
       drivers.Post("/register", handler.RegisterDriver)
       drivers.Get("/profile", handler.GetProfile)
       drivers.Put("/profile", handler.UpdateProfile)
       drivers.Post("/documents/:type", handler.UploadDocument) // :type = license, id_proof, etc.
       drivers.Post("/profile-photo", handler.UploadProfilePhoto)
       drivers.Patch("/status", handler.SetOnlineStatus)
       drivers.Post("/location", handler.UpdateLocation)
       drivers.Get("/location", handler.GetCurrentLocation)
   }
   ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/drivers/register` | Register as driver | Yes (User) |
| GET | `/api/v1/drivers/profile` | Get driver profile | Yes (Driver) |
| PUT | `/api/v1/drivers/profile` | Update profile | Yes (Driver) |
| POST | `/api/v1/drivers/documents/:type` | Upload document | Yes (Driver) |
| POST | `/api/v1/drivers/profile-photo` | Upload photo | Yes (Driver) |
| PATCH | `/api/v1/drivers/status` | Go online/offline | Yes (Driver) |
| POST | `/api/v1/drivers/location` | Update location | Yes (Driver) |
| GET | `/api/v1/drivers/location` | Get current location | Yes (Driver) |

#### S3 Bucket Structure

```
goorder-bucket/
└── drivers/
    └── {driver_id}/
        ├── profile.jpg
        ├── license.jpg
        ├── id_proof.jpg
        ├── vehicle_registration.jpg
        └── insurance.jpg
```

#### Deliverables
- ✅ Driver registration
- ✅ Document upload and verification
- ✅ Profile management
- ✅ Online/offline status
- ✅ Location tracking
- ✅ Location history
- ✅ Admin approval workflow
- ✅ Document expiry validation

#### Testing Criteria
- Can register as driver
- Documents uploaded to S3
- Cannot go online without approval
- Cannot go online with expired documents
- Location updated in real-time
- Location history stored
- Online status toggled correctly

---

### Sprint 12: Driver Module - Delivery Management (Week 12)

#### Goals
- Delivery assignment to drivers
- Driver accepts/declines delivery
- Pickup and delivery flow
- Driver earnings calculation
- Delivery history

#### Database Schema

```sql
-- Migration: 000012_create_delivery_tables.up.sql

CREATE TABLE deliveries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID UNIQUE NOT NULL REFERENCES orders(id),
    driver_id UUID REFERENCES drivers(id),
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- pending, assigned, accepted, picked_up, on_the_way, delivered, cancelled
    pickup_location JSONB NOT NULL,
    delivery_location JSONB NOT NULL,
    distance DECIMAL(10, 2), -- in kilometers
    estimated_time INT, -- in minutes
    actual_time INT, -- in minutes
    delivery_fee DECIMAL(10, 2) NOT NULL,
    driver_earning DECIMAL(10, 2), -- Driver's cut
    pickup_code VARCHAR(10),
    delivery_code VARCHAR(10),
    assigned_at TIMESTAMP,
    accepted_at TIMESTAMP,
    picked_up_at TIMESTAMP,
    delivered_at TIMESTAMP,
    cancelled_at TIMESTAMP,
    cancellation_reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE delivery_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    delivery_id UUID NOT NULL REFERENCES deliveries(id) ON DELETE CASCADE,
    driver_id UUID NOT NULL REFERENCES drivers(id),
    status VARCHAR(50) DEFAULT 'pending', -- pending, accepted, declined, expired
    expires_at TIMESTAMP NOT NULL,
    responded_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE driver_earnings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID NOT NULL REFERENCES drivers(id),
    delivery_id UUID NOT NULL REFERENCES deliveries(id),
    amount DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending', -- pending, paid
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_deliveries_order_id ON deliveries(order_id);
CREATE INDEX idx_deliveries_driver_id ON deliveries(driver_id);
CREATE INDEX idx_deliveries_status ON deliveries(status);
CREATE INDEX idx_delivery_requests_delivery_id ON delivery_requests(delivery_id);
CREATE INDEX idx_delivery_requests_driver_id ON delivery_requests(driver_id);
CREATE INDEX idx_delivery_requests_status ON delivery_requests(status);
CREATE INDEX idx_driver_earnings_driver_id ON driver_earnings(driver_id);
```

#### Tasks

1. **Delivery Models**
   ```go
   // internal/modules/delivery/models/delivery.go
   type Delivery struct {
       ID                 uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
       OrderID            uuid.UUID      `gorm:"uniqueIndex;not null" json:"order_id"`
       DriverID           *uuid.UUID     `gorm:"index" json:"driver_id,omitempty"`
       Status             string         `gorm:"not null;default:pending;index" json:"status"`
       PickupLocation     datatypes.JSON `gorm:"type:jsonb;not null" json:"pickup_location"`
       DeliveryLocation   datatypes.JSON `gorm:"type:jsonb;not null" json:"delivery_location"`
       Distance           *float64       `json:"distance,omitempty"`
       EstimatedTime      *int           `json:"estimated_time,omitempty"`
       ActualTime         *int           `json:"actual_time,omitempty"`
       DeliveryFee        float64        `gorm:"not null" json:"delivery_fee"`
       DriverEarning      *float64       `json:"driver_earning,omitempty"`
       PickupCode         string         `json:"pickup_code"`
       DeliveryCode       string         `json:"delivery_code"`
       AssignedAt         *time.Time     `json:"assigned_at,omitempty"`
       AcceptedAt         *time.Time     `json:"accepted_at,omitempty"`
       PickedUpAt         *time.Time     `json:"picked_up_at,omitempty"`
       DeliveredAt        *time.Time     `json:"delivered_at,omitempty"`
       CancelledAt        *time.Time     `json:"cancelled_at,omitempty"`
       CancellationReason *string        `json:"cancellation_reason,omitempty"`
       CreatedAt          time.Time      `json:"created_at"`
       UpdatedAt          time.Time      `json:"updated_at"`
       
       Order  Order   `gorm:"foreignKey:OrderID" json:"order,omitempty"`
       Driver *Driver `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
   }
   
   type DeliveryRequest struct {
       ID         uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
       DeliveryID uuid.UUID  `gorm:"not null;index" json:"delivery_id"`
       DriverID   uuid.UUID  `gorm:"not null;index" json:"driver_id"`
       Status     string     `gorm:"default:pending;index" json:"status"`
       ExpiresAt  time.Time  `gorm:"not null" json:"expires_at"`
       RespondedAt *time.Time `json:"responded_at,omitempty"`
       CreatedAt  time.Time  `json:"created_at"`
       
       Delivery Delivery `gorm:"foreignKey:DeliveryID" json:"delivery,omitempty"`
       Driver   Driver   `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
   }
   
   type DriverEarning struct {
       ID         uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
       DriverID   uuid.UUID  `gorm:"not null;index" json:"driver_id"`
       DeliveryID uuid.UUID  `gorm:"not null" json:"delivery_id"`
       Amount     float64    `gorm:"not null" json:"amount"`
       Status     string     `gorm:"default:pending" json:"status"`
       PaidAt     *time.Time `json:"paid_at,omitempty"`
       CreatedAt  time.Time  `json:"created_at"`
   }
   ```

2. **Delivery DTOs**
   ```go
   // internal/modules/delivery/dto/delivery.go
   type DeliveryResponse struct {
       ID               uuid.UUID      `json:"id"`
       OrderID          uuid.UUID      `json:"order_id"`
       OrderNumber      string         `json:"order_number"`
       Store            StoreBasicInfo `json:"store"`
       Customer         CustomerInfo   `json:"customer"`
       Status           string         `json:"status"`
       PickupLocation   LocationInfo   `json:"pickup_location"`
       DeliveryLocation LocationInfo   `json:"delivery_location"`
       Distance         *float64       `json:"distance,omitempty"`
       EstimatedTime    *int           `json:"estimated_time,omitempty"`
       DeliveryFee      float64        `json:"delivery_fee"`
       DriverEarning    *float64       `json:"driver_earning,omitempty"`
       PickupCode       string         `json:"pickup_code,omitempty"`
       DeliveryCode     string         `json:"delivery_code,omitempty"`
       AcceptedAt       *time.Time     `json:"accepted_at,omitempty"`
       PickedUpAt       *time.Time     `json:"picked_up_at,omitempty"`
   }
   
   type PendingDeliveryRequest struct {
       ID            uuid.UUID      `json:"id"`
       DeliveryID    uuid.UUID      `json:"delivery_id"`
       OrderNumber   string         `json:"order_number"`
       Store         StoreBasicInfo `json:"store"`
       PickupAddress string         `json:"pickup_address"`
       DeliveryFee   float64        `json:"delivery_fee"`
       Distance      *float64       `json:"distance,omitempty"`
       ExpiresAt     time.Time      `json:"expires_at"`
       ExpiresIn     int            `json:"expires_in"` // seconds
   }
   
   type AcceptDeliveryRequest struct {
       RequestID string `json:"request_id" validate:"required,uuid"`
   }
   
   type VerifyPickupRequest struct {
       PickupCode string `json:"pickup_code" validate:"required,len=6"`
   }
   
   type CompleteDeliveryRequest struct {
       DeliveryCode string `json:"delivery_code" validate:"required,len=6"`
       Photo        string `json:"photo"` // Optional delivery proof photo
   }
   
   type EarningsResponse struct {
       TodayEarnings     float64         `json:"today_earnings"`
       WeekEarnings      float64         `json:"week_earnings"`
       MonthEarnings     float64         `json:"month_earnings"`
       TotalEarnings     float64         `json:"total_earnings"`
       PendingEarnings   float64         `json:"pending_earnings"`
       CompletedToday    int             `json:"completed_today"`
       RecentDeliveries  []EarningDetail `json:"recent_deliveries"`
   }
   
   type EarningDetail struct {
       DeliveryID  uuid.UUID `json:"delivery_id"`
       OrderNumber string    `json:"order_number"`
       Amount      float64   `json:"amount"`
       Status      string    `json:"status"`
       CompletedAt time.Time `json:"completed_at"`
   }
   ```

3. **Delivery Repository**
   ```go
   // internal/modules/delivery/repository/delivery_repository.go
   type DeliveryRepository interface {
       CreateDelivery(delivery *models.Delivery) error
       GetDeliveryByID(id uuid.UUID) (*models.Delivery, error)
       GetDeliveryByOrderID(orderID uuid.UUID) (*models.Delivery, error)
       UpdateDelivery(delivery *models.Delivery) error
       GetDriverDeliveries(driverID uuid.UUID, status string) ([]*models.Delivery, error)
       
       // Delivery requests
       CreateDeliveryRequest(req *models.DeliveryRequest) error
       GetPendingRequests(driverID uuid.UUID) ([]*models.DeliveryRequest, error)
       GetDeliveryRequest(id uuid.UUID) (*models.DeliveryRequest, error)
       UpdateRequestStatus(id uuid.UUID, status string) error
       ExpireOldRequests() error
       
       // Earnings
       CreateEarning(earning *models.DriverEarning) error
       GetDriverEarnings(driverID uuid.UUID, status string) ([]*models.DriverEarning, error)
       GetEarningsSummary(driverID uuid.UUID, from, to time.Time) (float64, error)
   }
   ```

4. **Delivery Service**
   ```go
   // internal/modules/delivery/services/delivery_service.go
   type DeliveryService interface {
       // For system (when order is ready)
       AssignDelivery(orderID uuid.UUID) error
       FindNearbyDrivers(lat, lng, radiusKM float64) ([]*models.Driver, error)
       
       // For drivers
       GetPendingRequests(driverID uuid.UUID) ([]*dto.PendingDeliveryRequest, error)
       AcceptDeliveryRequest(driverID, requestID uuid.UUID) (*dto.DeliveryResponse, error)
       DeclineDeliveryRequest(driverID, requestID uuid.UUID) error
       
       GetActiveDelivery(driverID uuid.UUID) (*dto.DeliveryResponse, error)
       GetDeliveryHistory(driverID uuid.UUID, page, limit int) ([]*dto.DeliveryResponse, int64, error)
       
       VerifyPickup(driverID, deliveryID uuid.UUID, req *dto.VerifyPickupRequest) error
       CompleteDelivery(driverID, deliveryID uuid.UUID, req *dto.CompleteDeliveryRequest) error
       
       GetEarnings(driverID uuid.UUID) (*dto.EarningsResponse, error)
   }
   ```

5. **Delivery Assignment Logic**
   ```go
   // internal/modules/delivery/services/assign_delivery.go
   func (s *DeliveryService) AssignDelivery(orderID uuid.UUID) error {
       order, err := s.orderRepo.GetOrderByID(orderID)
       if err != nil {
           return err
       }
       
       // Get store location
       store, _ := s.storeRepo.GetStoreByID(order.StoreID)
       
       // Parse delivery address
       var deliveryAddr DeliveryAddress
       json.Unmarshal(order.DeliveryAddress, &deliveryAddr)
       
       // Calculate distance
       distance := geo.CalculateDistance(
           store.Latitude, store.Longitude,
           deliveryAddr.Latitude, deliveryAddr.Longitude,
       )
       
       // Generate codes
       pickupCode := generateCode(6)
       deliveryCode := generateCode(6)
       
       // Create delivery
       delivery := &models.Delivery{
           OrderID:          order.ID,
           Status:           "pending",
           PickupLocation:   buildLocationJSON(store),
           DeliveryLocation: buildLocationJSON(deliveryAddr),
           Distance:         &distance,
           EstimatedTime:    calculateEstimatedTime(distance),
           DeliveryFee:      order.DeliveryFee,
           PickupCode:       pickupCode,
           DeliveryCode:     deliveryCode,
       }
       
       err = s.repo.CreateDelivery(delivery)
       if err != nil {
           return err
       }
       
       // Find nearby drivers
       drivers, err := s.FindNearbyDrivers(store.Latitude, store.Longitude, 10.0)
       if err != nil || len(drivers) == 0 {
           return errors.New("no drivers available")
       }
       
       // Send requests to drivers (in order of proximity)
       for i, driver := range drivers {
           req := &models.DeliveryRequest{
               DeliveryID: delivery.ID,
               DriverID:   driver.ID,
               Status:     "pending",
               ExpiresAt:  time.Now().Add(30 * time.Second), // 30 seconds to respond
           }
           
           s.repo.CreateDeliveryRequest(req)
           
           // Send push notification
           s.notificationService.NotifyDriver(
               driver.UserID,
               "New Delivery Request",
               fmt.Sprintf("Delivery fee: $%.2f, Distance: %.2f km", delivery.DeliveryFee, distance),
           )
           
           // Only send to 3 drivers at a time
           if i >= 2 {
               break
           }
       }
       
       return nil
   }
   
   func (s *DeliveryService) FindNearbyDrivers(lat, lng, radiusKM float64) ([]*models.Driver, error) {
       // Get online drivers
       drivers, err := s.driverRepo.GetOnlineDrivers()
       if err != nil {
           return nil, err
       }
       
       // Filter by distance and sort
       var nearby []*models.Driver
       for _, driver := range drivers {
           if driver.CurrentLatitude == nil || driver.CurrentLongitude == nil {
               continue
           }
           
           distance := geo.CalculateDistance(lat, lng, *driver.CurrentLatitude, *driver.CurrentLongitude)
           if distance <= radiusKM {
               nearby = append(nearby, driver)
           }
       }
       
       // Sort by distance, rating, acceptance rate
       sort.Slice(nearby, func(i, j int) bool {
           // Prioritize by acceptance rate and rating
           return nearby[i].AcceptanceRate > nearby[j].AcceptanceRate
       })
       
       return nearby, nil
   }
   
   func generateCode(length int) string {
       chars := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
       code := make([]byte, length)
       for i := range code {
           code[i] = chars[rand.Intn(len(chars))]
       }
       return string(code)
   }
   
   func calculateEstimatedTime(distanceKM float64) *int {
       // Average speed 30 km/h
       minutes := int((distanceKM / 30.0) * 60)
       return &minutes
   }
   ```

6. **Accept/Decline Delivery**
   ```go
   // internal/modules/delivery/services/accept_delivery.go
   func (s *DeliveryService) AcceptDeliveryRequest(driverID, requestID uuid.UUID) (*dto.DeliveryResponse, error) {
       request, err := s.repo.GetDeliveryRequest(requestID)
       if err != nil {
           return nil, err
       }
       
       // Verify driver
       if request.DriverID != driverID {
           return nil, errors.New("unauthorized")
       }
       
       // Check if expired
       if time.Now().After(request.ExpiresAt) {
           return nil, errors.New("request has expired")
       }
       
       // Check if already accepted by another driver
       delivery, _ := s.repo.GetDeliveryByID(request.DeliveryID)
       if delivery.DriverID != nil {
           return nil, errors.New("delivery already accepted")
       }
       
       // Accept delivery
       now := time.Now()
       delivery.DriverID = &driverID
       delivery.Status = "accepted"
       delivery.AcceptedAt = &now
       delivery.AssignedAt = &now
       
       // Calculate driver earning (80% of delivery fee)
       earning := delivery.DeliveryFee * 0.80
       delivery.DriverEarning = &earning
       
       err = s.repo.UpdateDelivery(delivery)
       if err != nil {
           return nil, err
       }
       
       // Update request status
       s.repo.UpdateRequestStatus(requestID, "accepted")
       
       // Cancel other pending requests for this delivery
       s.cancelOtherRequests(delivery.ID, requestID)
       
       // Update order status
       s.orderRepo.UpdateOrderStatus(delivery.OrderID, "assigned", &driverID)
       
       // Create earning record
       s.repo.CreateEarning(&models.DriverEarning{
           DriverID:   driverID,
           DeliveryID: delivery.ID,
           Amount:     earning,
           Status:     "pending",
       })
       
       // Notify customer
       order, _ := s.orderRepo.GetOrderByID(delivery.OrderID)
       driver, _ := s.driverRepo.GetDriverByID(driverID)
       s.notificationService.NotifyUser(
           order.UserID,
           "Driver Assigned",
           fmt.Sprintf("Driver %s is on the way to pick up your order", driver.User.Name),
       )
       
       return s.buildDeliveryResponse(delivery), nil
   }
   
   func (s *DeliveryService) DeclineDeliveryRequest(driverID, requestID uuid.UUID) error {
       request, err := s.repo.GetDeliveryRequest(requestID)
       if err != nil {
           return err
       }
       
       if request.DriverID != driverID {
           return errors.New("unauthorized")
       }
       
       // Update request
       s.repo.UpdateRequestStatus(requestID, "declined")
       
       // Update driver acceptance rate
       s.updateAcceptanceRate(driverID, false)
       
       // Check if we need to send to more drivers
       delivery, _ := s.repo.GetDeliveryByID(request.DeliveryID)
       if delivery.DriverID == nil {
           // Send to next available driver
           s.sendToNextDriver(delivery.ID)
       }
       
       return nil
   }
   ```

7. **Pickup and Delivery Flow**
   ```go
   // internal/modules/delivery/services/pickup_delivery.go
   func (s *DeliveryService) VerifyPickup(driverID, deliveryID uuid.UUID, req *dto.VerifyPickupRequest) error {
       delivery, err := s.repo.GetDeliveryByID(deliveryID)
       if err != nil {
           return err
       }
       
       // Verify driver
       if delivery.DriverID == nil || *delivery.DriverID != driverID {
           return errors.New("unauthorized")
       }
       
       // Verify code
       if delivery.PickupCode != req.PickupCode {
           return errors.New("invalid pickup code")
       }
       
       // Update status
       now := time.Now()
       delivery.Status = "picked_up"
       delivery.PickedUpAt = &now
       
       err = s.repo.UpdateDelivery(delivery)
       if err != nil {
           return err
       }
       
       // Update order status
       s.orderRepo.UpdateOrderStatus(delivery.OrderID, "picked_up", delivery.DriverID)
       
       // Notify customer
       order, _ := s.orderRepo.GetOrderByID(delivery.OrderID)
       s.notificationService.NotifyUser(
           order.UserID,
           "Order Picked Up",
           "Your order is on the way!",
       )
       
       return nil
   }
   
   func (s *DeliveryService) CompleteDelivery(driverID, deliveryID uuid.UUID, req *dto.CompleteDeliveryRequest) error {
       delivery, err := s.repo.GetDeliveryByID(deliveryID)
       if err != nil {
           return err
       }
       
       if delivery.DriverID == nil || *delivery.DriverID != driverID {
           return errors.New("unauthorized")
       }
       
       // Verify code
       if delivery.DeliveryCode != req.DeliveryCode {
           return errors.New("invalid delivery code")
       }
       
       // Calculate actual time
       actualTime := int(time.Since(*delivery.PickedUpAt).Minutes())
       
       // Update status
       now := time.Now()
       delivery.Status = "delivered"
       delivery.DeliveredAt = &now
       delivery.ActualTime = &actualTime
       
       err = s.repo.UpdateDelivery(delivery)
       if err != nil {
           return err
       }
       
       // Update order status
       s.orderRepo.UpdateOrderStatus(delivery.OrderID, "delivered", delivery.DriverID)
       
       // Update driver stats
       s.driverRepo.IncrementCompletedDeliveries(driverID)
       
       // Mark earning as completed
       s.repo.UpdateEarningStatus(delivery.ID, "completed")
       
       // Notify customer
       order, _ := s.orderRepo.GetOrderByID(delivery.OrderID)
       s.notificationService.NotifyUser(
           order.UserID,
           "Order Delivered",
           "Your order has been delivered. Enjoy!",
       )
       
       // Notify store
       s.notificationService.NotifyStore(
           order.StoreID,
           "Order Delivered",
           fmt.Sprintf("Order %s has been delivered", order.OrderNumber),
       )
       
       return nil
   }
   ```

8. **Driver Handlers**
   ```go
   // internal/modules/delivery/handlers/delivery_handler.go
   func (h *DeliveryHandler) GetPendingRequests(c *fiber.Ctx) error
   func (h *DeliveryHandler) AcceptRequest(c *fiber.Ctx) error
   func (h *DeliveryHandler) DeclineRequest(c *fiber.Ctx) error
   func (h *DeliveryHandler) GetActiveDelivery(c *fiber.Ctx) error
   func (h *DeliveryHandler) GetDeliveryHistory(c *fiber.Ctx) error
   func (h *DeliveryHandler) VerifyPickup(c *fiber.Ctx) error
   func (h *DeliveryHandler) CompleteDelivery(c *fiber.Ctx) error
   func (h *DeliveryHandler) GetEarnings(c *fiber.Ctx) error
   ```

9. **Routes Setup**
   ```go
   // Add to internal/modules/delivery/routes.go
   deliveries := app.Group("/api/v1/drivers/deliveries", authMiddleware)
   
   deliveries.Get("/pending", handler.GetPendingRequests)
   deliveries.Post("/:id/accept", handler.AcceptRequest)
   deliveries.Post("/:id/decline", handler.DeclineRequest)
   deliveries.Get("/active", handler.GetActiveDelivery)
   deliveries.Get("/history", handler.GetDeliveryHistory)
   deliveries.Post("/:id/pickup", handler.VerifyPickup)
   deliveries.Post("/:id/complete", handler.CompleteDelivery)
   
   earnings := app.Group("/api/v1/drivers/earnings", authMiddleware)
   earnings.Get("/", handler.GetEarnings)
   ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/drivers/deliveries/pending` | Get pending delivery requests | Yes (Driver) |
| POST | `/api/v1/drivers/deliveries/:id/accept` | Accept delivery | Yes (Driver) |
| POST | `/api/v1/drivers/deliveries/:id/decline` | Decline delivery | Yes (Driver) |
| GET | `/api/v1/drivers/deliveries/active` | Get active delivery | Yes (Driver) |
| GET | `/api/v1/drivers/deliveries/history` | Delivery history | Yes (Driver) |
| POST | `/api/v1/drivers/deliveries/:id/pickup` | Verify pickup with code | Yes (Driver) |
| POST | `/api/v1/drivers/deliveries/:id/complete` | Complete delivery with code | Yes (Driver) |
| GET | `/api/v1/drivers/earnings` | View earnings | Yes (Driver) |

#### Deliverables
- ✅ Delivery assignment system
- ✅ Driver matching algorithm
- ✅ Accept/decline delivery
- ✅ Pickup verification with codes
- ✅ Delivery completion with codes
- ✅ Driver earnings calculation
- ✅ Earnings tracking
- ✅ Real-time notifications
- ✅ Acceptance rate tracking

#### Testing Criteria
- Delivery assigned to nearest drivers
- Driver can accept/decline
- Pickup code validates correctly
- Delivery code validates correctly
- Earnings calculated correctly (80% split)
- Driver stats updated
- Order status synchronized
- Notifications sent to all parties

---

### Sprint 13: Payment Module - PayMob Integration (Week 13)

#### Goals
- Integrate PayMob payment gateway
- Card payment processing
- Mobile wallet payment
- Cash on Delivery (COD)
- Payment webhooks
- Refund processing

#### Database Schema

```sql
-- Already created in Sprint 9, but adding more fields
ALTER TABLE payments ADD COLUMN metadata JSONB;
ALTER TABLE payments ADD COLUMN payment_url TEXT;
ALTER TABLE payments ADD COLUMN iframe_url TEXT;

CREATE TABLE payment_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id UUID NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    transaction_type VARCHAR(50) NOT NULL, -- charge, refund, void
    amount DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL,
    gateway_response JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_payment_transactions_payment_id ON payment_transactions(payment_id);
```

#### Tasks

1. **PayMob Configuration**
   ```go
   // internal/pkg/paymob/config.go
   type PayMobConfig struct {
       APIKey         string
       IntegrationID  string
       IFrameID       string
       HMAC          string
       BaseURL       string
   }
   
   func NewPayMobConfig() *PayMobConfig {
       return &PayMobConfig{
           APIKey:        os.Getenv("PAYMOB_API_KEY"),
           IntegrationID: os.Getenv("PAYMOB_INTEGRATION_ID"),
           IFrameID:      os.Getenv("PAYMOB_IFRAME_ID"),
           HMAC:         os.Getenv("PAYMOB_HMAC"),
           BaseURL:      "https://accept.paymob.com/api",
       }
   }
   ```

2. **PayMob Client**
   ```go
   // internal/pkg/paymob/client.go
   type PayMobClient struct {
       config     *PayMobConfig
       httpClient *http.Client
       authToken  string
   }
   
   func NewPayMobClient(config *PayMobConfig) *PayMobClient {
       return &PayMobClient{
           config:     config,
           httpClient: &http.Client{Timeout: 30 * time.Second},
       }
   }
   
   func (c *PayMobClient) Authenticate() error {
       // POST /auth/tokens
       body := map[string]string{
           "api_key": c.config.APIKey,
       }
       
       resp, err := c.post("/auth/tokens", body)
       if err != nil {
           return err
       }
       
       var result struct {
           Token string `json:"token"`
       }
       json.Unmarshal(resp, &result)
       c.authToken = result.Token
       
       return nil
   }
   
   func (c *PayMobClient) CreateOrder(amountCents int, merchantOrderID string) (string, error) {
       // POST /ecommerce/orders
       body := map[string]interface{}{
           "auth_token":       c.authToken,
           "delivery_needed":  "false",
           "amount_cents":     amountCents,
           "currency":         "EGP",
           "merchant_order_id": merchantOrderID,
       }
       
       resp, err := c.post("/ecommerce/orders", body)
       if err != nil {
           return "", err
       }
       
       var result struct {
           ID int `json:"id"`
       }
       json.Unmarshal(resp, &result)
       
       return strconv.Itoa(result.ID), nil
   }
   
   func (c *PayMobClient) CreatePaymentKey(orderID string, amount int, billing BillingData) (string, error) {
       // POST /acceptance/payment_keys
       body := map[string]interface{}{
           "auth_token":     c.authToken,
           "amount_cents":   amount,
           "expiration":     3600,
           "order_id":       orderID,
           "billing_data":   billing,
           "currency":       "EGP",
           "integration_id": c.config.IntegrationID,
       }
       
       resp, err := c.post("/acceptance/payment_keys", body)
       if err != nil {
           return "", err
       }
       
       var result struct {
           Token string `json:"token"`
       }
       json.Unmarshal(resp, &result)
       
       return result.Token, nil
   }
   
   func (c *PayMobClient) GetIFrameURL(paymentToken string) string {
       return fmt.Sprintf("https://accept.paymob.com/api/acceptance/iframes/%s?payment_token=%s",
           c.config.IFrameID, paymentToken)
   }
   
   type BillingData struct {
       FirstName    string `json:"first_name"`
       LastName     string `json:"last_name"`
       Email        string `json:"email"`
       PhoneNumber  string `json:"phone_number"`
       Street       string `json:"street"`
       City         string `json:"city"`
       Country      string `json:"country"`
       PostalCode   string `json:"postal_code"`
   }
   ```

3. **Payment Service**
   ```go
   // internal/modules/payment/services/payment_service.go
   type PaymentService interface {
       InitiatePayment(orderID uuid.UUID) (*dto.PaymentResponse, error)
       VerifyPayment(orderID uuid.UUID, transactionID string) error
       HandleWebhook(payload map[string]interface{}) error
       ProcessRefund(orderID uuid.UUID, reason string) error
       GetPaymentStatus(orderID uuid.UUID) (*dto.PaymentStatusResponse, error)
   }
   
   type paymentService struct {
       repo         PaymentRepository
       orderRepo    OrderRepository
       userRepo     UserRepository
       paymobClient *paymob.PayMobClient
       config       *paymob.PayMobConfig
   }
   ```

4. **Initiate Payment**
   ```go
   // internal/modules/payment/services/initiate.go
   func (s *paymentService) InitiatePayment(orderID uuid.UUID) (*dto.PaymentResponse, error) {
       order, err := s.orderRepo.GetOrderByID(orderID)
       if err != nil {
           return nil, err
       }
       
       // Check if payment already exists
       existing, _ := s.repo.GetPaymentByOrderID(orderID)
       if existing != nil && existing.Status == "completed" {
           return nil, errors.New("order already paid")
       }
       
       // Handle COD
       if order.PaymentMethod != nil && *order.PaymentMethod == "cod" {
           return s.handleCOD(order)
       }
       
       // Get user details
       user, _ := s.userRepo.GetUserByID(order.UserID)
       
       // Parse delivery address
       var deliveryAddr DeliveryAddress
       json.Unmarshal(order.DeliveryAddress, &deliveryAddr)
       
       // Authenticate with PayMob
       err = s.paymobClient.Authenticate()
       if err != nil {
           return nil, err
       }
       
       // Create PayMob order
       amountCents := int(order.Total * 100)
       paymobOrderID, err := s.paymobClient.CreateOrder(amountCents, order.OrderNumber)
       if err != nil {
           return nil, err
       }
       
       // Create billing data
       billing := paymob.BillingData{
           FirstName:   user.Name,
           LastName:    user.Name,
           Email:       user.Email,
           PhoneNumber: deliveryAddr.Phone,
           Street:      deliveryAddr.AddressLine1,
           City:        deliveryAddr.City,
           Country:     "EG",
           PostalCode:  "00000",
       }
       
       // Create payment key
       paymentKey, err := s.paymobClient.CreatePaymentKey(paymobOrderID, amountCents, billing)
       if err != nil {
           return nil, err
       }
       
       // Get iframe URL
       iframeURL := s.paymobClient.GetIFrameURL(paymentKey)
       
       // Create or update payment record
       payment := &models.Payment{
           OrderID:           order.ID,
           Amount:            order.Total,
           Currency:          "EGP",
           Method:            *order.PaymentMethod,
           Status:            "pending",
           PayMobOrderID:     &paymobOrderID,
           IFrameURL:         &iframeURL,
       }
       
       if existing != nil {
           payment.ID = existing.ID
           s.repo.UpdatePayment(payment)
       } else {
           s.repo.CreatePayment(payment)
       }
       
       return &dto.PaymentResponse{
           PaymentID:  payment.ID,
           OrderID:    order.ID,
           Amount:     order.Total,
           Currency:   "EGP",
           Status:     "pending",
           PaymentURL: iframeURL,
           IFrameURL:  iframeURL,
       }, nil
   }
   
   func (s *paymentService) handleCOD(order *models.Order) (*dto.PaymentResponse, error) {
       payment := &models.Payment{
           OrderID:  order.ID,
           Amount:   order.Total,
           Currency: "EGP",
           Method:   "cod",
           Status:   "pending",
       }
       
       s.repo.CreatePayment(payment)
       
       // Update order payment status
       s.orderRepo.UpdatePaymentStatus(order.ID, "pending_cod")
       
       return &dto.PaymentResponse{
           PaymentID: payment.ID,
           OrderID:   order.ID,
           Amount:    order.Total,
           Currency:  "EGP",
           Status:    "pending",
           Method:    "cod",
       }, nil
   }
   ```

5. **Webhook Handler**
   ```go
   // internal/modules/payment/services/webhook.go
   func (s *paymentService) HandleWebhook(payload map[string]interface{}) error {
       // Verify HMAC
       if !s.verifyHMAC(payload) {
           return errors.New("invalid HMAC")
       }
       
       // Extract data
       obj := payload["obj"].(map[string]interface{})
       success := obj["success"].(bool)
       orderID := obj["order"].(map[string]interface{})["merchant_order_id"].(string)
       transactionID := fmt.Sprintf("%v", obj["id"])
       amount := obj["amount_cents"].(float64) / 100
       
       // Find order by order number
       order, err := s.orderRepo.GetOrderByNumber(orderID)
       if err != nil {
           return err
       }
       
       // Get payment
       payment, _ := s.repo.GetPaymentByOrderID(order.ID)
       
       if success {
           // Payment successful
           now := time.Now()
           payment.Status = "completed"
           payment.TransactionID = &transactionID
           payment.PaidAt = &now
           
           s.repo.UpdatePayment(payment)
           
           // Update order payment status
           s.orderRepo.UpdatePaymentStatus(order.ID, "paid")
           
           // Create transaction record
           s.repo.CreateTransaction(&models.PaymentTransaction{
               PaymentID:       payment.ID,
               TransactionType: "charge",
               Amount:          amount,
               Status:          "success",
               GatewayResponse: payload,
           })
           
           // Notify user
           s.notificationService.NotifyUser(
               order.UserID,
               "Payment Successful",
               fmt.Sprintf("Your payment of %.2f EGP has been confirmed", amount),
           )
       } else {
           // Payment failed
           payment.Status = "failed"
           s.repo.UpdatePayment(payment)
           
           s.orderRepo.UpdatePaymentStatus(order.ID, "failed")
           
           // Notify user
           s.notificationService.NotifyUser(
               order.UserID,
               "Payment Failed",
               "Your payment was not successful. Please try again.",
           )
       }
       
       return nil
   }
   
   func (s *paymentService) verifyHMAC(payload map[string]interface{}) bool {
       // Extract values
       obj := payload["obj"].(map[string]interface{})
       amountCents := fmt.Sprintf("%.0f", obj["amount_cents"].(float64))
       createdAt := obj["created_at"].(string)
       currency := obj["currency"].(string)
       errorOccurred := fmt.Sprintf("%v", obj["error_occured"])
       hasParentTransaction := fmt.Sprintf("%v", obj["has_parent_transaction"])
       id := fmt.Sprintf("%.0f", obj["id"].(float64))
       integrationID := fmt.Sprintf("%.0f", obj["integration_id"].(float64))
       is3dSecure := fmt.Sprintf("%v", obj["is_3d_secure"])
       isAuth := fmt.Sprintf("%v", obj["is_auth"])
       isCapture := fmt.Sprintf("%v", obj["is_capture"])
       isRefunded := fmt.Sprintf("%v", obj["is_refunded"])
       isStandalonePayment := fmt.Sprintf("%v", obj["is_standalone_payment"])
       isVoided := fmt.Sprintf("%v", obj["is_voided"])
       orderID := fmt.Sprintf("%.0f", obj["order"].(map[string]interface{})["id"].(float64))
       owner := fmt.Sprintf("%.0f", obj["owner"].(float64))
       pendingFalse := fmt.Sprintf("%v", obj["pending"])
       sourceDataPan := obj["source_data"].(map[string]interface{})["pan"].(string)
       sourceDataSubType := obj["source_data"].(map[string]interface{})["sub_type"].(string)
       sourceDataType := obj["source_data"].(map[string]interface{})["type"].(string)
       success := fmt.Sprintf("%v", obj["success"])
       
       // Concatenate
       concat := amountCents + createdAt + currency + errorOccurred + hasParentTransaction +
           id + integrationID + is3dSecure + isAuth + isCapture + isRefunded +
           isStandalonePayment + isVoided + orderID + owner + pendingFalse +
           sourceDataPan + sourceDataSubType + sourceDataType + success
       
       // Calculate HMAC
       h := hmac.New(sha512.New, []byte(s.config.HMAC))
       h.Write([]byte(concat))
       calculatedHMAC := hex.EncodeToString(h.Sum(nil))
       
       receivedHMAC := payload["hmac"].(string)
       
       return calculatedHMAC == receivedHMAC
   }
   ```

6. **Refund Processing**
   ```go
   // internal/modules/payment/services/refund.go
   func (s *paymentService) ProcessRefund(orderID uuid.UUID, reason string) error {
       payment, err := s.repo.GetPaymentByOrderID(orderID)
       if err != nil {
           return err
       }
       
       if payment.Status != "completed" {
           return errors.New("cannot refund unpaid order")
       }
       
       if payment.Method == "cod" {
           // COD refund (manual process)
           payment.Status = "refunded"
           now := time.Now()
           payment.RefundedAt = &now
           s.repo.UpdatePayment(payment)
           
           s.repo.CreateTransaction(&models.PaymentTransaction{
               PaymentID:       payment.ID,
               TransactionType: "refund",
               Amount:          payment.Amount,
               Status:          "pending_manual",
           })
           
           return nil
       }
       
       // PayMob refund (would need refund API integration)
       // For now, mark as refund_pending
       payment.Status = "refund_pending"
       s.repo.UpdatePayment(payment)
       
       // Create transaction
       s.repo.CreateTransaction(&models.PaymentTransaction{
           PaymentID:       payment.ID,
           TransactionType: "refund",
           Amount:          payment.Amount,
           Status:          "pending",
       })
       
       // Notify user
       order, _ := s.orderRepo.GetOrderByID(orderID)
       s.notificationService.NotifyUser(
           order.UserID,
           "Refund Initiated",
           fmt.Sprintf("Refund of %.2f EGP has been initiated. It will be processed within 3-5 business days.", payment.Amount),
       )
       
       return nil
   }
   ```

7. **Payment Handlers**
   ```go
   // internal/modules/payment/handlers/payment_handler.go
   func (h *PaymentHandler) InitiatePayment(c *fiber.Ctx) error
   func (h *PaymentHandler) GetPaymentStatus(c *fiber.Ctx) error
   func (h *PaymentHandler) HandleWebhook(c *fiber.Ctx) error
   func (h *PaymentHandler) RequestRefund(c *fiber.Ctx) error
   ```

8. **Routes Setup**
   ```go
   // internal/modules/payment/routes.go
   func SetupPaymentRoutes(app *fiber.App, handler *handlers.PaymentHandler, authMiddleware fiber.Handler) {
       payments := app.Group("/api/v1/payments")
       
       // Protected routes
       payments.Post("/initiate", authMiddleware, handler.InitiatePayment)
       payments.Get("/:orderId/status", authMiddleware, handler.GetPaymentStatus)
       payments.Post("/:orderId/refund", authMiddleware, handler.RequestRefund)
       
       // Public webhook (no auth)
       payments.Post("/webhook", handler.HandleWebhook)
   }
   ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/payments/initiate` | Initiate payment for order | Yes |
| GET | `/api/v1/payments/:orderId/status` | Get payment status | Yes |
| POST | `/api/v1/payments/:orderId/refund` | Request refund | Yes |
| POST | `/api/v1/payments/webhook` | PayMob webhook callback | No |

#### Deliverables
- ✅ PayMob integration
- ✅ Card payment processing
- ✅ Payment iframe generation
- ✅ Webhook handling
- ✅ HMAC verification
- ✅ COD support
- ✅ Refund processing
- ✅ Payment transaction logging

#### Testing Criteria
- Payment initiated successfully
- IFrame URL generated
- Webhook received and verified
- Payment status updated correctly
- Order payment status synchronized
- COD orders handled
- Refunds initiated
- Notifications sent

---

*Due to character limits, I'll continue with the remaining sprints (14-21) in your next request. Would you like me to continue with the rest?*
