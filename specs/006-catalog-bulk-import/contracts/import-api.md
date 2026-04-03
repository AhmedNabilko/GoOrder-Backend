# API Contract: Catalog Bulk Import

**Endpoint**: `POST /api/v1/admin/stores/:store_id/catalog/import`

## Request

**Content-Type**: `multipart/form-data`

**Authorization**: Bearer token with `admin` role required

**Parts**:

| Part Name | Type | Required | Description |
|-----------|------|----------|-------------|
| file_items | file (CSV) | yes | Menu items CSV |
| file_groups | file (CSV) | yes | Modifier groups CSV |
| file_values | file (CSV) | yes | Modifier values CSV |
| file_translations | file (CSV) | yes | Translations CSV |

**Size Limit**: Combined file size must not exceed 15MB

### CSV Schemas

#### items.csv
```
handle,category_slug,price_base,price_compare_at,is_active,sort_order,image_url
classic-burger,fast-food,12.99,15.99,true,0,https://example.com/burger.jpg
```

#### modifier_groups.csv
```
handle,item_handle,modifier_type,min_select,max_select,sort_order
size-variant,classic-burger,Variant,1,1,0
toppings,classic-burger,Option,0,5,1
```

#### modifier_values.csv
```
handle,group_handle,price_adjustment,is_available,sort_order
small,size-variant,0,true,0
large,size-variant,2.00,true,1
bacon,toppings,1.50,true,0
```

#### translations.csv
```
handle,lang,name,description
classic-burger,en,Classic Burger,Our signature beef patty
classic-burger,ar,برجر كلاسيكي,شريحة لحم بقري
size-variant,en,Size,Choose your size
small,en,Small,Regular size
large,en,Large,Extra large
bacon,en,Bacon,Crispy bacon strips
```

## Response

### 201 Created — Import Successful

```json
{
  "message": "Catalog import completed successfully",
  "data": {
    "created": {
      "items": 1,
      "groups": 2,
      "values": 3,
      "translations": 6
    },
    "skipped_handles": [],
    "failed_images": []
  }
}
```

### 400 Bad Request — Validation Errors

```json
{
  "message": "Import validation failed",
  "errors": [
    {
      "file": "items.csv",
      "row": 3,
      "handle": "bad-item",
      "issue": "category_slug 'nonexistent' does not exist"
    },
    {
      "file": "modifier_groups.csv",
      "row": 1,
      "handle": "orphan-group",
      "issue": "item_handle 'missing-item' not found in items.csv"
    },
    {
      "file": "translations.csv",
      "row": 5,
      "handle": "classic-burger",
      "issue": "missing required English translation"
    }
  ]
}
```

### 401 Unauthorized
```json
{
  "message": "Authentication required"
}
```

### 403 Forbidden — Non-Admin User
```json
{
  "message": "Forbidden: admin role required"
}
```

### 404 Not Found — Store Does Not Exist
```json
{
  "message": "Store not found"
}
```

### 409 Conflict — Concurrent Import
```json
{
  "message": "Another import is already in progress for this store"
}
```

### 413 Payload Too Large
```json
{
  "message": "Combined CSV file size exceeds 15MB limit"
}
```

### 500 Internal Server Error
```json
{
  "message": "Internal server error during import"
}
```

## HTTP Status Codes Summary

| Code | Condition |
|------|-----------|
| 201 | Import completed successfully |
| 400 | CSV validation errors (structural or relational) |
| 401 | Missing or invalid auth token |
| 403 | User is not admin |
| 404 | Store not found |
| 409 | Concurrent import in progress |
| 413 | Combined CSV size > 15MB |
| 500 | Transaction failure, S3 upload failure, unhandled error |
