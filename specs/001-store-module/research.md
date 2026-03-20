# Technical Research: Store Module

**Date**: 2026-03-18  
**Feature**: Store Module (001-store-module)  
**Purpose**: Document technical decisions, patterns, and implementation approaches for the Store Module

---

## 1. Geolocation Distance Calculation

### Requirement
Calculate distance between customer location and stores for proximity-based search and sorting (FR-011).

### Research Findings

**Haversine Formula**: Industry-standard formula for calculating great-circle distance between two points on a sphere given their latitude and longitude.

Formula:
```
a = sin²(Δφ/2) + cos(φ1) × cos(φ2) × sin²(Δλ/2)
c = 2 × atan2(√a, √(1−a))
d = R × c
```

Where:
- φ = latitude (in radians)
- λ = longitude (in radians)
- R = Earth's radius (mean radius = 6371 km)
- d = distance

**Accuracy**: Within 0.5% for distances up to 500 km (well within requirements for delivery platform).

**Go Implementation Pattern**:
```go
package service

import (
	"math"
)

const earthRadiusKm = 6371.0

// CalculateDistance returns the distance in kilometers between two points.
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	φ1 := lat1 * math.Pi / 180
	φ2 := lat2 * math.Pi / 180
	Δφ := (lat2 - lat1) * math.Pi / 180
	Δλ := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(Δφ/2)*math.Sin(Δφ/2) +
		math.Cos(φ1)*math.Cos(φ2)*
		math.Sin(Δλ/2)*math.Sin(Δλ/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}
```

**Decision**: Implement Haversine in Go service layer (no external library needed). Simple, accurate, and meets performance requirements (<2s for 1000 stores).

**Alternative Considered**: PostGIS extension for PostgreSQL geospatial queries. **Rejected** because:
- Adds complexity (new PostgreSQL extension)
- Overkill for simple distance calculation
- Go implementation is fast enough for initial scale (1000 stores)
- Can migrate to PostGIS later if needed (no breaking changes)

---

## 2. AWS S3 Integration for Image Storage

### Requirement
Store logo and cover images securely with 5 MB file size limit (FR-014, FR-015).

### Research Findings

**AWS SDK for Go v2**: Official SDK with improved API design and context support.

**Installation**:
```bash
go get github.com/aws/aws-sdk-go-v2/service/s3
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/credentials
```

**Recommended Patterns**:

1. **Client Initialization** (singleton pattern):
```go
package service

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func NewS3Client(ctx context.Context, region, accessKey, secretKey string) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		),
		config.WithHTTPClient(&http.Client{
			Timeout: 10 * time.Second, // Explicit timeout per constitution
		}),
	)
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(cfg), nil
}
```

2. **Upload Pattern**:
```go
func (s *ImageService) UploadLogo(ctx context.Context, storeID uuid.UUID, file io.Reader, contentType string, size int64) (string, error) {
	key := fmt.Sprintf("stores/%s/logo.jpg", storeID)
	
	_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucketName),
		Key:           aws.String(key),
		Body:          file,
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
		ACL:           types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return "", err
	}
	
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucketName, s.region, key), nil
}
```

3. **Delete Pattern** (when replacing images):
```go
func (s *ImageService) DeleteImage(ctx context.Context, url string) error {
	key := extractKeyFromURL(url) // Parse key from S3 URL
	
	_, err := s.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	})
	return err
}
```

**Folder Structure**:
```
bucket-name/
└── stores/
    ├── {store-id-1}/
    │   ├── logo.jpg
    │   └── cover.jpg
    └── {store-id-2}/
        ├── logo.jpg
        └── cover.jpg
```

**Security Considerations**:
- ✅ Use IAM credentials (not root account)
- ✅ Enable bucket versioning (for accidental deletes)
- ✅ Set CORS policy for frontend access
- ✅ Use signed URLs for private content (not needed for MVP - logos/covers are public)

**Decision**: Use AWS SDK v2 with explicit 10-second timeout. Store images with public-read ACL. Delete old images when replaced to control storage costs.

---

## 3. GORM JSONB Handling for Operating Hours

### Requirement
Store optional operating hours per weekday as display-only data (FR-016).

### Research Findings

**Data Structure** (informational only - not used for availability logic):
```go
type OperatingHours map[string]DayHours

type DayHours struct {
	Open   string `json:"open"`    // "09:00" format (24-hour)
	Close  string `json:"close"`   // "22:00" format (24-hour)
	Closed bool   `json:"closed"`  // true if closed all day
}

// Example:
{
	"monday": {"open": "09:00", "close": "22:00", "closed": false},
	"tuesday": {"open": "09:00", "close": "22:00", "closed": false},
	"sunday": {"open": "", "close": "", "closed": true}
}
```

**GORM Pattern** (PostgreSQL JSONB):
```go
// In models/store.go
type Store struct {
	models.BaseModel
	// ... other fields ...
	OperatingHours datatypes.JSON `gorm:"type:jsonb" json:"operating_hours,omitempty"`
}

// Usage in repository:
var store Store
db.First(&store, "id = ?", id)
// GORM automatically marshals/unmarshals JSONB ↔ datatypes.JSON
```

**Validation Pattern**:
```go
// In dto/update_store_request.go
type UpdateStoreRequest struct {
	OperatingHours *map[string]DayHours `json:"operating_hours,omitempty" validate:"omitempty,dive"`
}

// Custom validator for DayHours format:
func ValidateOperatingHours(hours map[string]DayHours) error {
	validDays := []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
	for day, schedule := range hours {
		if !contains(validDays, day) {
			return fmt.Errorf("invalid day: %s", day)
		}
		if !schedule.Closed {
			if !isValidTime(schedule.Open) || !isValidTime(schedule.Close) {
				return fmt.Errorf("invalid time format for %s", day)
			}
		}
	}
	return nil
}
```

**Decision**: Store as optional JSONB field using `gorm.io/datatypes`. No separate table needed (simpler, no joins). Operating hours are informational only - actual availability controlled by `is_open` boolean flag.

---

## 4. Full-Text Search on Store Translations

### Requirement
Search stores by name/description in customer's language (FR-010, FR-017).

### Research Findings

**Existing Infrastructure**: 
- `store_translations` table already exists (created in Sprint 3 - migration `20260305000001_create_i18n_tables.sql`)
- Index exists: `CREATE INDEX idx_store_translations_search ON store_translations (field, lang, value)`
- Pattern used by categories module (EAV translations)

**Query Pattern** (from categories repository):
```go
// Search stores by name/description in specific language
func (r *StoreRepository) SearchByText(ctx context.Context, query string, lang string) ([]uuid.UUID, error) {
	var storeIDs []uuid.UUID
	
	err := r.db.WithContext(ctx).
		Model(&models.StoreTranslation{}).
		Select("DISTINCT store_id").
		Where("lang = ?", lang).
		Where("field IN (?)", []string{"name", "description"}).
		Where("LOWER(value) LIKE ?", "%"+strings.ToLower(query)+"%").
		Pluck("store_id", &storeIDs).Error
	
	return storeIDs, err
}
```

**Performance Optimization Options**:
1. **Current approach**: B-tree index on (field, lang, value) - works for `LIKE` queries
2. **Future optimization**: PostgreSQL full-text search (tsvector/tsquery) if performance degrades
3. **Future optimization**: Dedicated search service (Elasticsearch) for advanced features

**Decision**: Use existing EAV pattern with GORM queries filtering on `store_translations.value` with `LIKE`. Adequate for MVP scale (1000 stores, <2s requirement). Index on (field, lang, value) already exists.

**Localization Strategy**:
```go
// In service layer:
func (s *StoreService) Search(ctx context.Context, req *dto.SearchRequest, lang string) (*dto.SearchResponse, error) {
	// 1. Get store IDs matching text search (if query provided)
	var storeIDs []uuid.UUID
	if req.Query != "" {
		ids, err := s.repo.SearchByText(ctx, req.Query, lang)
		if err != nil {
			return nil, err
		}
		storeIDs = ids
	}
	
	// 2. Apply other filters (category, location, rating, status)
	stores, total, err := s.repo.SearchStores(ctx, storeIDs, req.Filters)
	if err != nil {
		return nil, err
	}
	
	// 3. Enrich with translations in customer's language
	results := s.enrichWithTranslations(stores, lang)
	
	return &dto.SearchResponse{Stores: results, Total: total}, nil
}
```

---

## 5. Image Validation (Format, Size, Dimensions)

### Requirement
Validate uploaded images: format (JPG/PNG), size (≤5 MB) (FR-014).

### Research Findings

**Go Standard Library Pattern**:
```go
package service

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
)

const maxImageSize = 5 * 1024 * 1024 // 5 MB

func ValidateImage(file multipart.File, header *multipart.FileHeader) error {
	// 1. Check file size
	if header.Size > maxImageSize {
		return errors.BadRequest("Image size exceeds 5 MB limit", nil)
	}
	
	// 2. Check MIME type
	contentType := header.Header.Get("Content-Type")
	if contentType != "image/jpeg" && contentType != "image/png" {
		return errors.BadRequest("Only JPEG and PNG images are supported", nil)
	}
	
	// 3. Verify actual image format (prevents MIME spoofing)
	data, err := io.ReadAll(file)
	if err != nil {
		return errors.BadRequest("Failed to read image", err)
	}
	
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return errors.BadRequest("Invalid image file", err)
	}
	
	if format != "jpeg" && format != "png" {
		return errors.BadRequest("Only JPEG and PNG images are supported", nil)
	}
	
	// Reset file reader for S3 upload
	file.Seek(0, io.SeekStart)
	
	return nil
}
```

**Optional Dimension Validation** (not in spec, but good practice):
```go
// Optional: Check minimum dimensions
config, _, _ := image.DecodeConfig(bytes.NewReader(data))
if config.Width < 100 || config.Height < 100 {
	return errors.BadRequest("Image must be at least 100x100 pixels", nil)
}
```

**Decision**: Validate size, MIME type, and actual image format using Go standard library. No external dependencies needed. Optional dimension validation can be added later if needed.

---

## 6. Geospatial Indexing in PostgreSQL

### Requirement
Efficient location-based queries for stores within delivery radius (FR-010).

### Research Findings

**Option 1: Simple Bounding Box Filter** (Recommended for MVP):
```sql
-- Quick rectangular approximation (lat/lng degrees ~ km)
SELECT * FROM stores
WHERE latitude BETWEEN @minLat AND @maxLat
  AND longitude BETWEEN @minLng AND @maxLng
  AND status = 'approved'
  AND is_open = true;

-- Then calculate exact distance in application layer using Haversine
```

**Pros**:
- No PostgreSQL extensions required
- Simple B-tree indexes on latitude/longitude
- Fast for initial scale (1000 stores)
- Works with existing GORM patterns

**Cons**:
- Not exact (bounding box includes corners outside radius)
- Requires application-layer distance calculation

**Option 2: PostGIS Extension** (Future optimization):
```sql
-- Enable extension
CREATE EXTENSION postgis;

-- Add geography column
ALTER TABLE stores ADD COLUMN location geography(POINT, 4326);

-- Update from lat/lng
UPDATE stores SET location = ST_SetSRID(ST_MakePoint(longitude, latitude), 4326);

-- Query within radius
SELECT * FROM stores
WHERE ST_DWithin(location, ST_SetSRID(ST_MakePoint(@lng, @lat), 4326), @radius_meters)
  AND status = 'approved';
```

**Pros**:
- Exact distance calculation in database
- Efficient spatial indexing (GiST/BRIN)
- Scales to millions of stores

**Cons**:
- Additional PostgreSQL extension
- More complex migrations and queries
- Overkill for initial scale

**Decision**: 
- **MVP**: Use bounding box filter + application-layer Haversine (Option 1)
- **Future**: Migrate to PostGIS when store count exceeds 5,000 or search performance degrades
- **Migration path**: Add `location` geography column alongside existing lat/lng, gradually migrate queries

**GORM Query Pattern**:
```go
func (r *StoreRepository) SearchNearby(ctx context.Context, lat, lng, radiusKm float64) ([]models.Store, error) {
	// Rough approximation: 1 degree latitude ≈ 111 km
	latDelta := radiusKm / 111.0
	lngDelta := radiusKm / (111.0 * math.Cos(lat*math.Pi/180))
	
	var stores []models.Store
	err := r.db.WithContext(ctx).
		Where("latitude BETWEEN ? AND ?", lat-latDelta, lat+latDelta).
		Where("longitude BETWEEN ? AND ?", lng-lngDelta, lng+lngDelta).
		Where("status = ?", "approved").
		Find(&stores).Error
	
	// Filter to exact radius in service layer using Haversine
	return stores, err
}
```

---

## 7. EAV Translation Pattern (Existing Infrastructure)

### Requirement
Bilingual content for store name/description (FR-001, FR-017).

### Research Findings

**Existing Pattern** (from categories module):
```go
// models/store_translation.go
type StoreTranslation struct {
	models.BaseModel
	StoreID uuid.UUID `gorm:"type:uuid;not null" json:"store_id"`
	Field   string    `gorm:"type:varchar(100);not null" json:"field"`
	Lang    string    `gorm:"type:varchar(10);not null" json:"lang"`
	Value   string    `gorm:"type:text;not null" json:"value"`
}

// Example rows:
// | store_id | field        | lang | value                  |
// |----------|--------------|------|------------------------|
// | uuid-1   | name         | en   | Pizza Palace           |
// | uuid-1   | name         | ar   | قصر البيتزا            |
// | uuid-1   | description  | en   | Best pizza in town     |
// | uuid-1   | description  | ar   | أفضل بيتزا في المدينة  |
```

**CRUD Operations** (based on categories repository pattern):
```go
// Create store with translations (transaction)
func (r *StoreRepository) Create(ctx context.Context, store *models.Store, translations []models.StoreTranslation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(store).Error; err != nil {
			return err
		}
		for i := range translations {
			translations[i].StoreID = store.ID
		}
		if len(translations) > 0 {
			if err := tx.Create(&translations).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Upsert translations (update existing or insert new)
func (r *StoreRepository) UpsertTranslations(ctx context.Context, translations []models.StoreTranslation) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "store_id"}, {Name: "field"}, {Name: "lang"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&translations).Error
}

// Get store with translations
func (r *StoreRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Store, error) {
	var store models.Store
	err := r.db.WithContext(ctx).
		Preload("Translations").
		First(&store, "id = ?", id).Error
	return &store, err
}
```

**DTO Enrichment Pattern**:
```go
// Convert Store + Translations to localized DTO
func (s *StoreService) toDTO(store *models.Store, lang string) *dto.StoreResponse {
	response := &dto.StoreResponse{
		ID:        store.ID,
		OwnerID:   store.OwnerID,
		Status:    store.Status,
		// ... copy other scalar fields ...
	}
	
	// Extract translations for requested language
	for _, t := range store.Translations {
		if t.Lang == lang {
			switch t.Field {
			case "name":
				response.Name = t.Value
			case "description":
				response.Description = t.Value
			}
		}
	}
	
	return response
}
```

**Decision**: Use existing EAV pattern from categories module. Table already exists (`store_translations` with indexes). Pattern proven to work for bilingual content. Unique constraint on (store_id, field, lang) prevents duplicates.

---

## 8. Store Status State Machine

### Requirement
Manage store lifecycle: pending → approved/rejected → active/suspended (FR-004, FR-007).

### Research Findings

**Valid State Transitions**:
```
pending → approved (admin approval)
pending → rejected (admin rejection with reason)
approved → active (store owner opens)
approved → suspended (admin enforcement action)
approved → rejected (admin reverts approval - edge case)
rejected → pending (store owner resubmits - not in MVP)
suspended → approved (admin restores)
```

**State Machine Implementation**:
```go
// models/store.go
type StoreStatus string

const (
	StatusPending   StoreStatus = "pending"
	StatusApproved  StoreStatus = "approved"
	StatusRejected  StoreStatus = "rejected"
	StatusSuspended StoreStatus = "suspended"
)

// service/store_service.go
func (s *StoreService) ApproveStore(ctx context.Context, storeID uuid.UUID) error {
	store, err := s.repo.GetByID(ctx, storeID)
	if err != nil {
		return err
	}
	
	// Validate transition
	if store.Status != StatusPending {
		return errors.BadRequest("Only pending stores can be approved", nil)
	}
	
	store.Status = StatusApproved
	return s.repo.Update(ctx, store)
}

func (s *StoreService) ToggleOpen(ctx context.Context, storeID uuid.UUID, open bool) error {
	store, err := s.repo.GetByID(ctx, storeID)
	if err != nil {
		return err
	}
	
	// Only approved stores can be toggled
	if store.Status != StatusApproved {
		return errors.BadRequest("Only approved stores can toggle open/closed", nil)
	}
	
	store.IsOpen = open
	return s.repo.Update(ctx, store)
}
```

**Database Design**:
```sql
CREATE TYPE store_status AS ENUM ('pending', 'approved', 'rejected', 'suspended');

ALTER TABLE stores ADD COLUMN status store_status NOT NULL DEFAULT 'pending';
ALTER TABLE stores ADD COLUMN is_open BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE stores ADD COLUMN rejection_reason TEXT;
```

**Decision**: Use PostgreSQL ENUM for status field. Validate transitions in service layer. Store rejection reason as nullable TEXT field. `is_open` flag is separate from status (approved stores can be open or closed).

---

## Summary of Technical Decisions

| Concern | Decision | Rationale |
|---------|----------|-----------|
| Distance calculation | Haversine formula in Go | Simple, accurate, fast enough for MVP |
| Image storage | AWS S3 with SDK v2 | Proven, scalable, meets constitution requirements |
| Operating hours | JSONB field (optional) | Simpler than separate table, informational only |
| Full-text search | EAV table with LIKE queries | Existing infrastructure, adequate for MVP |
| Image validation | Go stdlib (`image` package) | No external deps, validates format and size |
| Geospatial queries | Bounding box + Haversine | No PostGIS needed initially, easy migration path |
| Translations | EAV pattern (existing) | Proven by categories module, table exists |
| Status management | ENUM + state machine in service | Type-safe, validates transitions |

**Next Steps**: Proceed to Phase 1 (data-model.md, contracts/, quickstart.md)
