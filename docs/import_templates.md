---

# System Requirements Specification: Download Import Templates API

## 1. Objective

Provide a dedicated endpoint for administrative users to download a pre-formatted, `.zip` archive containing the required CSV templates for the Catalog Bulk Import API. This ensures users have the exact column headers and a contextual data example to successfully format their payloads, reducing client-side input errors.

## 2. API Contract

- **Endpoint:** `GET /api/v1/admin/catalog/import/templates`
- **Method:** `GET`
- **Authentication:** Required
- **Authorization:** **Admin Role Strictly Required.** \* **Response Content-Type:** `application/zip`
- **Response Headers:** \* `Content-Disposition: attachment; filename="catalog_import_templates.zip"`

**Expected Responses**

- `200 OK`: Request successful. Returns the binary ZIP archive.
- `401 Unauthorized`: User is not authenticated.
- `403 Forbidden`: User is authenticated but lacks the `admin` role.
- `500 Internal Server Error`: The server failed to read or transmit the embedded template file.

## 3. Archive Contents & Schemas

The downloaded `catalog_import_templates.zip` must contain exactly four CSV files. Each file must include the exact header row specified below, followed by a single row of illustrative sample data to demonstrate relational mapping (`handle` usage).

### File 1: `items_template.csv`

Defines the core structural entities.

```csv
handle,category_slug,price_base,price_compare_at,is_active,sort_order,image_url
item-burger-01,burgers-main,15.50,18.00,true,1,https://example.com/images/burger.jpg
```

### File 2: `modifier_groups_template.csv`

Defines the variant/option containers attached to items.

```csv
handle,item_handle,modifier_type,min_select,max_select,sort_order
group-size-01,item-burger-01,Variant,1,1,1
group-extras-01,item-burger-01,Option,0,3,2
```

### File 3: `modifier_values_template.csv`

Defines the specific choices attached to the modifier groups.

```csv
handle,group_handle,price_adjustment,is_available,sort_order
val-size-large,group-size-01,2.50,true,1
val-extra-cheese,group-extras-01,1.00,true,1
```

### File 4: `translations_template.csv`

The universal string dictionary mapping localized text to handles.

```csv
reference_handle,lang,name,description
item-burger-01,en,Classic Burger,A delicious beef patty with fresh lettuce and tomato.
item-burger-01,ar,برجر كلاسيك,شريحة لحم بقري لذيذة مع خس وطماطم طازجة.
group-size-01,en,Choose Size,
val-size-large,en,Large,
val-extra-cheese,en,Extra Cheese,
```

## 4. Implementation Constraints & Guidelines

1. **Static Asset Embedding:** To guarantee high performance and absolute reliability in containerized environments (Docker), the system must **not** rely on dynamic ZIP generation or external disk reads at runtime.
   - The ZIP file must be created statically during development.
   - The file must be compiled directly into the Go binary using the `//go:embed` directive.
2. **Zero-Allocation Streaming:**
   The Fiber handler should pass the embedded byte slice directly to the client response body (e.g., via `fiber.Ctx.Send()`) to minimize memory allocation overhead.
3. **Middleware Integration:**
   The endpoint must be registered behind the existing authentication and RBAC (Role-Based Access Control) middlewares used by the `admin` route group.
