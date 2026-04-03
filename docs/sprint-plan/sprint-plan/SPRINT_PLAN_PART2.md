# GoOrder Backend - Sprint Plan (Part 2)

## Sprints 7-21 Continuation

---

### Sprint 7: Product/Menu Module (Week 7)

#### Goals
- Implement product management for stores
- Product categories per store
- Product options and variations
- Image uploads for products
- Product availability management

#### Database Schema

```sql
-- Migration: 000007_create_product_tables.up.sql

CREATE TABLE product_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    name_en VARCHAR(100) NOT NULL,
    name_ar VARCHAR(100) NOT NULL,
    description_en TEXT,
    description_ar TEXT,
    display_order INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    category_id UUID REFERENCES product_categories(id) ON DELETE SET NULL,
    name_en VARCHAR(255) NOT NULL,
    name_ar VARCHAR(255) NOT NULL,
    description_en TEXT,
    description_ar TEXT,
    price DECIMAL(10, 2) NOT NULL,
    discount_price DECIMAL(10, 2),
    image_url TEXT,
    images JSONB, -- Additional images array
    is_available BOOLEAN DEFAULT TRUE,
    is_featured BOOLEAN DEFAULT FALSE,
    preparation_time INT DEFAULT 15, -- minutes
    stock_quantity INT, -- NULL = unlimited
    options JSONB, -- Product variations/options
    nutritional_info JSONB, -- Calories, protein, etc.
    display_order INT DEFAULT 0,
    total_orders INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE TABLE product_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    name_en VARCHAR(100) NOT NULL, -- Size, Extras, etc.
    name_ar VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL, -- single, multiple
    is_required BOOLEAN DEFAULT FALSE,
    display_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE product_option_values (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    option_id UUID NOT NULL REFERENCES product_options(id) ON DELETE CASCADE,
    value_en VARCHAR(100) NOT NULL, -- Small, Medium, Large
    value_ar VARCHAR(100) NOT NULL,
    price_adjustment DECIMAL(10, 2) DEFAULT 0.00, -- Additional price
    is_default BOOLEAN DEFAULT FALSE,
    display_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_product_categories_store_id ON product_categories(store_id);
CREATE INDEX idx_products_store_id ON products(store_id);
CREATE INDEX idx_products_category_id ON products(category_id);
CREATE INDEX idx_products_is_available ON products(is_available);
CREATE INDEX idx_product_options_product_id ON product_options(product_id);
CREATE INDEX idx_product_option_values_option_id ON product_option_values(option_id);
```

#### Tasks

1. **Product Models**
   ```go
   // internal/modules/product/models/product.go
   type ProductCategory struct {
       BaseModel
       StoreID       uuid.UUID `gorm:"not null;index" json:"store_id"`
       NameEN        string    `gorm:"not null" json:"name_en"`
       NameAR        string    `gorm:"not null" json:"name_ar"`
       DescriptionEN *string   `json:"description_en,omitempty"`
       DescriptionAR *string   `json:"description_ar,omitempty"`
       DisplayOrder  int       `gorm:"default:0" json:"display_order"`
       IsActive      bool      `gorm:"default:true" json:"is_active"`
   }
   
   type Product struct {
       BaseModel
       StoreID          uuid.UUID       `gorm:"not null;index" json:"store_id"`
       CategoryID       *uuid.UUID      `gorm:"index" json:"category_id,omitempty"`
       NameEN           string          `gorm:"not null" json:"name_en"`
       NameAR           string          `gorm:"not null" json:"name_ar"`
       DescriptionEN    *string         `json:"description_en,omitempty"`
       DescriptionAR    *string         `json:"description_ar,omitempty"`
       Price            float64         `gorm:"not null" json:"price"`
       DiscountPrice    *float64        `json:"discount_price,omitempty"`
       ImageURL         *string         `json:"image_url,omitempty"`
       Images           datatypes.JSON  `gorm:"type:jsonb" json:"images,omitempty"`
       IsAvailable      bool            `gorm:"default:true;index" json:"is_available"`
       IsFeatured       bool            `gorm:"default:false" json:"is_featured"`
       PreparationTime  int             `gorm:"default:15" json:"preparation_time"`
       StockQuantity    *int            `json:"stock_quantity,omitempty"`
       Options          []ProductOption `gorm:"foreignKey:ProductID" json:"options,omitempty"`
       NutritionalInfo  datatypes.JSON  `gorm:"type:jsonb" json:"nutritional_info,omitempty"`
       DisplayOrder     int             `gorm:"default:0" json:"display_order"`
       TotalOrders      int             `gorm:"default:0" json:"total_orders"`
       
       Store    Store            `gorm:"foreignKey:StoreID" json:"store,omitempty"`
       Category *ProductCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
   }
   
   type ProductOption struct {
       ID           uuid.UUID              `gorm:"type:uuid;primary_key" json:"id"`
       ProductID    uuid.UUID              `gorm:"not null;index" json:"product_id"`
       NameEN       string                 `gorm:"not null" json:"name_en"`
       NameAR       string                 `gorm:"not null" json:"name_ar"`
       Type         string                 `gorm:"not null" json:"type"` // single, multiple
       IsRequired   bool                   `gorm:"default:false" json:"is_required"`
       DisplayOrder int                    `gorm:"default:0" json:"display_order"`
       Values       []ProductOptionValue   `gorm:"foreignKey:OptionID" json:"values,omitempty"`
       CreatedAt    time.Time              `json:"created_at"`
   }
   
   type ProductOptionValue struct {
       ID              uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
       OptionID        uuid.UUID `gorm:"not null;index" json:"option_id"`
       ValueEN         string    `gorm:"not null" json:"value_en"`
       ValueAR         string    `gorm:"not null" json:"value_ar"`
       PriceAdjustment float64   `gorm:"default:0.00" json:"price_adjustment"`
       IsDefault       bool      `gorm:"default:false" json:"is_default"`
       DisplayOrder    int       `gorm:"default:0" json:"display_order"`
       CreatedAt       time.Time `json:"created_at"`
   }
   ```

2. **Product DTOs**
   ```go
   // internal/modules/product/dto/product.go
   type CreateProductRequest struct {
       CategoryID      string                    `json:"category_id" validate:"omitempty,uuid"`
       NameEN          string                    `json:"name_en" validate:"required,min=2"`
       NameAR          string                    `json:"name_ar" validate:"required,min=2"`
       DescriptionEN   string                    `json:"description_en"`
       DescriptionAR   string                    `json:"description_ar"`
       Price           float64                   `json:"price" validate:"required,min=0"`
       DiscountPrice   *float64                  `json:"discount_price" validate:"omitempty,min=0"`
       PreparationTime int                       `json:"preparation_time" validate:"omitempty,min=0"`
       StockQuantity   *int                      `json:"stock_quantity" validate:"omitempty,min=0"`
       Options         []CreateProductOptionDTO  `json:"options"`
   }
   
   type CreateProductOptionDTO struct {
       NameEN       string                        `json:"name_en" validate:"required"`
       NameAR       string                        `json:"name_ar" validate:"required"`
       Type         string                        `json:"type" validate:"required,oneof=single multiple"`
       IsRequired   bool                          `json:"is_required"`
       DisplayOrder int                           `json:"display_order"`
       Values       []CreateProductOptionValueDTO `json:"values" validate:"required,min=1"`
   }
   
   type CreateProductOptionValueDTO struct {
       ValueEN         string  `json:"value_en" validate:"required"`
       ValueAR         string  `json:"value_ar" validate:"required"`
       PriceAdjustment float64 `json:"price_adjustment"`
       IsDefault       bool    `json:"is_default"`
       DisplayOrder    int     `json:"display_order"`
   }
   
   type UpdateProductRequest struct {
       CategoryID      *string  `json:"category_id" validate:"omitempty,uuid"`
       NameEN          string   `json:"name_en" validate:"omitempty,min=2"`
       NameAR          string   `json:"name_ar" validate:"omitempty,min=2"`
       DescriptionEN   string   `json:"description_en"`
       DescriptionAR   string   `json:"description_ar"`
       Price           *float64 `json:"price" validate:"omitempty,min=0"`
       DiscountPrice   *float64 `json:"discount_price" validate:"omitempty,min=0"`
       PreparationTime *int     `json:"preparation_time" validate:"omitempty,min=0"`
       StockQuantity   *int     `json:"stock_quantity" validate:"omitempty,min=0"`
       IsAvailable     *bool    `json:"is_available"`
       IsFeatured      *bool    `json:"is_featured"`
   }
   
   type ProductResponse struct {
       ID              uuid.UUID                `json:"id"`
       StoreID         uuid.UUID                `json:"store_id"`
       CategoryID      *uuid.UUID               `json:"category_id,omitempty"`
       Name            string                   `json:"name"`
       Description     string                   `json:"description"`
       Price           float64                  `json:"price"`
       DiscountPrice   *float64                 `json:"discount_price,omitempty"`
       ImageURL        *string                  `json:"image_url,omitempty"`
       Images          []string                 `json:"images,omitempty"`
       IsAvailable     bool                     `json:"is_available"`
       IsFeatured      bool                     `json:"is_featured"`
       PreparationTime int                      `json:"preparation_time"`
       StockQuantity   *int                     `json:"stock_quantity,omitempty"`
       Options         []ProductOptionResponse  `json:"options,omitempty"`
       Category        *CategoryResponse        `json:"category,omitempty"`
       CreatedAt       time.Time                `json:"created_at"`
   }
   
   type ListProductsQuery struct {
       Page        int     `query:"page" validate:"omitempty,min=1"`
       Limit       int     `query:"limit" validate:"omitempty,min=1,max=100"`
       Search      string  `query:"search"`
       CategoryID  string  `query:"category_id" validate:"omitempty,uuid"`
       IsAvailable *bool   `query:"is_available"`
       IsFeatured  *bool   `query:"is_featured"`
       MinPrice    float64 `query:"min_price" validate:"omitempty,min=0"`
       MaxPrice    float64 `query:"max_price" validate:"omitempty,min=0"`
       SortBy      string  `query:"sort_by" validate:"omitempty,oneof=price name orders"`
   }
   ```

3. **Product Repository**
   ```go
   // internal/modules/product/repository/product_repository.go
   type ProductRepository interface {
       // Product CRUD
       CreateProduct(product *models.Product) error
       GetProductByID(id uuid.UUID) (*models.Product, error)
       GetProductsByStoreID(storeID uuid.UUID, filters *dto.ListProductsQuery) ([]*models.Product, int64, error)
       UpdateProduct(product *models.Product) error
       DeleteProduct(id uuid.UUID) error
       ToggleAvailability(id uuid.UUID, isAvailable bool) error
       UpdateStock(id uuid.UUID, quantity int) error
       
       // Category CRUD
       CreateCategory(category *models.ProductCategory) error
       GetCategoriesByStoreID(storeID uuid.UUID) ([]*models.ProductCategory, error)
       GetCategoryByID(id uuid.UUID) (*models.ProductCategory, error)
       UpdateCategory(category *models.ProductCategory) error
       DeleteCategory(id uuid.UUID) error
       
       // Options
       CreateProductOptions(options []*models.ProductOption) error
       GetProductOptions(productID uuid.UUID) ([]*models.ProductOption, error)
       DeleteProductOptions(productID uuid.UUID) error
   }
   ```

4. **Product Service**
   ```go
   // internal/modules/product/services/product_service.go
   type ProductService interface {
       // Product management
       CreateProduct(storeID uuid.UUID, req *dto.CreateProductRequest) (*dto.ProductResponse, error)
       GetProduct(id uuid.UUID, lang string) (*dto.ProductResponse, error)
       GetStoreProducts(storeID uuid.UUID, query *dto.ListProductsQuery, lang string) ([]*dto.ProductResponse, int64, error)
       UpdateProduct(storeID, productID uuid.UUID, req *dto.UpdateProductRequest) (*dto.ProductResponse, error)
       DeleteProduct(storeID, productID uuid.UUID) error
       ToggleAvailability(storeID, productID uuid.UUID, isAvailable bool) error
       UploadProductImage(storeID, productID uuid.UUID, file multipart.File, filename string) (*dto.ProductResponse, error)
       
       // Category management
       CreateCategory(storeID uuid.UUID, req *dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
       GetStoreCategories(storeID uuid.UUID, lang string) ([]*dto.CategoryResponse, error)
       UpdateCategory(storeID, categoryID uuid.UUID, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error)
       DeleteCategory(storeID, categoryID uuid.UUID) error
   }
   ```

5. **Product Handlers**
   ```go
   // internal/modules/product/handlers/product_handler.go
   func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error
   func (h *ProductHandler) GetProduct(c *fiber.Ctx) error
   func (h *ProductHandler) GetStoreProducts(c *fiber.Ctx) error
   func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error
   func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error
   func (h *ProductHandler) ToggleAvailability(c *fiber.Ctx) error
   func (h *ProductHandler) UploadImage(c *fiber.Ctx) error
   
   func (h *ProductHandler) CreateCategory(c *fiber.Ctx) error
   func (h *ProductHandler) GetCategories(c *fiber.Ctx) error
   func (h *ProductHandler) UpdateCategory(c *fiber.Ctx) error
   func (h *ProductHandler) DeleteCategory(c *fiber.Ctx) error
   ```

6. **Routes Setup**
   ```go
   // internal/modules/product/routes.go
   func SetupProductRoutes(app *fiber.App, handler *handlers.ProductHandler, authMiddleware fiber.Handler) {
       // Public routes
       stores := app.Group("/api/v1/stores/:storeId")
       stores.Get("/products", handler.GetStoreProducts)
       stores.Get("/products/:id", handler.GetProduct)
       stores.Get("/categories", handler.GetCategories)
       
       // Store owner routes
       products := app.Group("/api/v1/stores/:storeId/products", authMiddleware)
       products.Post("/", handler.CreateProduct)
       products.Put("/:id", handler.UpdateProduct)
       products.Delete("/:id", handler.DeleteProduct)
       products.Patch("/:id/availability", handler.ToggleAvailability)
       products.Post("/:id/image", handler.UploadImage)
       
       categories := app.Group("/api/v1/stores/:storeId/categories", authMiddleware)
       categories.Post("/", handler.CreateCategory)
       categories.Put("/:id", handler.UpdateCategory)
       categories.Delete("/:id", handler.DeleteCategory)
   }
   ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/stores/:storeId/products` | List store products | No |
| GET | `/api/v1/stores/:storeId/products/:id` | Get product details | No |
| GET | `/api/v1/stores/:storeId/categories` | List categories | No |
| POST | `/api/v1/stores/:storeId/products` | Create product | Yes (Owner) |
| PUT | `/api/v1/stores/:storeId/products/:id` | Update product | Yes (Owner) |
| DELETE | `/api/v1/stores/:storeId/products/:id` | Delete product | Yes (Owner) |
| PATCH | `/api/v1/stores/:storeId/products/:id/availability` | Toggle availability | Yes (Owner) |
| POST | `/api/v1/stores/:storeId/products/:id/image` | Upload image | Yes (Owner) |
| POST | `/api/v1/stores/:storeId/categories` | Create category | Yes (Owner) |
| PUT | `/api/v1/stores/:storeId/categories/:id` | Update category | Yes (Owner) |
| DELETE | `/api/v1/stores/:storeId/categories/:id` | Delete category | Yes (Owner) |

#### Deliverables
- ✅ Product CRUD operations
- ✅ Product categories per store
- ✅ Product options and variations
- ✅ Product image uploads
- ✅ Stock management
- ✅ Availability toggle
- ✅ Bilingual product data
- ✅ Product search and filtering

#### Testing Criteria
- Can create product with options
- Options support multiple languages
- Stock quantity tracked correctly
- Can toggle product availability
- Product images uploaded to S3
- Search and filtering work correctly
- Only store owner can manage products

---

### Sprint 8: Cart Module (Week 8)

#### Goals
- Implement shopping cart functionality
- Cart validation (store open, product availability)
- Cart item options handling
- Price calculation
- One store per cart enforcement

#### Database Schema

```sql
-- Migration: 000008_create_cart_tables.up.sql

CREATE TABLE carts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    store_id UUID REFERENCES stores(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id)
);

CREATE TABLE cart_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cart_id UUID NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id),
    quantity INT NOT NULL CHECK (quantity > 0),
    price DECIMAL(10, 2) NOT NULL, -- Price at time of adding
    options JSONB, -- Selected options
    special_instructions TEXT,
    subtotal DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_carts_user_id ON carts(user_id);
CREATE INDEX idx_cart_items_cart_id ON cart_items(cart_id);
CREATE INDEX idx_cart_items_product_id ON cart_items(product_id);
```

#### Tasks

1. **Cart Models**
   ```go
   // internal/modules/cart/models/cart.go
   type Cart struct {
       ID        uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
       UserID    uuid.UUID  `gorm:"not null;uniqueIndex" json:"user_id"`
       StoreID   *uuid.UUID `json:"store_id,omitempty"`
       Items     []CartItem `gorm:"foreignKey:CartID" json:"items,omitempty"`
       CreatedAt time.Time  `json:"created_at"`
       UpdatedAt time.Time  `json:"updated_at"`
       
       User  User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
       Store *Store `gorm:"foreignKey:StoreID" json:"store,omitempty"`
   }
   
   type CartItem struct {
       ID                   uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
       CartID               uuid.UUID      `gorm:"not null;index" json:"cart_id"`
       ProductID            uuid.UUID      `gorm:"not null;index" json:"product_id"`
       Quantity             int            `gorm:"not null" json:"quantity"`
       Price                float64        `gorm:"not null" json:"price"`
       Options              datatypes.JSON `gorm:"type:jsonb" json:"options,omitempty"`
       SpecialInstructions  *string        `json:"special_instructions,omitempty"`
       Subtotal             float64        `gorm:"not null" json:"subtotal"`
       CreatedAt            time.Time      `json:"created_at"`
       UpdatedAt            time.Time      `json:"updated_at"`
       
       Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
   }
   
   type SelectedOption struct {
       OptionID      uuid.UUID   `json:"option_id"`
       OptionName    string      `json:"option_name"`
       SelectedValue []ValueInfo `json:"selected_value"` // Array for multiple selection
   }
   
   type ValueInfo struct {
       ValueID         uuid.UUID `json:"value_id"`
       Value           string    `json:"value"`
       PriceAdjustment float64   `json:"price_adjustment"`
   }
   ```

2. **Cart DTOs**
   ```go
   // internal/modules/cart/dto/cart.go
   type AddToCartRequest struct {
       ProductID           string            `json:"product_id" validate:"required,uuid"`
       Quantity            int               `json:"quantity" validate:"required,min=1"`
       Options             []SelectedOption  `json:"options"`
       SpecialInstructions string            `json:"special_instructions"`
   }
   
   type UpdateCartItemRequest struct {
       Quantity            int               `json:"quantity" validate:"required,min=1"`
       Options             []SelectedOption  `json:"options"`
       SpecialInstructions string            `json:"special_instructions"`
   }
   
   type CartResponse struct {
       ID        uuid.UUID          `json:"id"`
       StoreID   *uuid.UUID         `json:"store_id,omitempty"`
       Store     *StoreBasicInfo    `json:"store,omitempty"`
       Items     []CartItemResponse `json:"items"`
       Subtotal  float64            `json:"subtotal"`
       ItemCount int                `json:"item_count"`
       CreatedAt time.Time          `json:"created_at"`
       UpdatedAt time.Time          `json:"updated_at"`
   }
   
   type CartItemResponse struct {
       ID                  uuid.UUID        `json:"id"`
       ProductID           uuid.UUID        `json:"product_id"`
       ProductName         string           `json:"product_name"`
       ProductImage        *string          `json:"product_image,omitempty"`
       Quantity            int              `json:"quantity"`
       Price               float64          `json:"price"`
       Options             []SelectedOption `json:"options,omitempty"`
       SpecialInstructions *string          `json:"special_instructions,omitempty"`
       Subtotal            float64          `json:"subtotal"`
       IsAvailable         bool             `json:"is_available"` // Product still available
   }
   
   type StoreBasicInfo struct {
       ID      uuid.UUID `json:"id"`
       Name    string    `json:"name"`
       LogoURL *string   `json:"logo_url,omitempty"`
       IsOpen  bool      `json:"is_open"`
   }
   ```

3. **Cart Repository**
   ```go
   // internal/modules/cart/repository/cart_repository.go
   type CartRepository interface {
       GetOrCreateCart(userID uuid.UUID) (*models.Cart, error)
       GetCartByUserID(userID uuid.UUID) (*models.Cart, error)
       UpdateCart(cart *models.Cart) error
       ClearCart(userID uuid.UUID) error
       
       AddItem(item *models.CartItem) error
       GetCartItem(cartID, itemID uuid.UUID) (*models.CartItem, error)
       UpdateItem(item *models.CartItem) error
       RemoveItem(cartID, itemID uuid.UUID) error
       GetCartItems(cartID uuid.UUID) ([]*models.CartItem, error)
       ClearCartItems(cartID uuid.UUID) error
   }
   ```

4. **Cart Service**
   ```go
   // internal/modules/cart/services/cart_service.go
   type CartService interface {
       GetCart(userID uuid.UUID, lang string) (*dto.CartResponse, error)
       AddToCart(userID uuid.UUID, req *dto.AddToCartRequest, lang string) (*dto.CartResponse, error)
       UpdateCartItem(userID, itemID uuid.UUID, req *dto.UpdateCartItemRequest, lang string) (*dto.CartResponse, error)
       RemoveCartItem(userID, itemID uuid.UUID, lang string) (*dto.CartResponse, error)
       ClearCart(userID uuid.UUID) error
       ValidateCart(userID uuid.UUID) (*dto.CartValidationResponse, error)
   }
   ```

5. **Cart Validation Logic**
   ```go
   // internal/modules/cart/services/validation.go
   func (s *CartService) ValidateCart(userID uuid.UUID) (*dto.CartValidationResponse, error) {
       cart, err := s.repo.GetCartByUserID(userID)
       if err != nil {
           return nil, err
       }
       
       var errors []string
       var warnings []string
       
       // Check if store is open
       if cart.Store != nil && !cart.Store.IsOpen {
           errors = append(errors, "Store is currently closed")
       }
       
       // Check if store is approved
       if cart.Store != nil && cart.Store.Status != "approved" {
           errors = append(errors, "Store is not available")
       }
       
       // Validate each item
       for _, item := range cart.Items {
           product, err := s.productRepo.GetProductByID(item.ProductID)
           if err != nil {
               errors = append(errors, fmt.Sprintf("Product %s not found", item.ProductID))
               continue
           }
           
           // Check availability
           if !product.IsAvailable {
               errors = append(errors, fmt.Sprintf("%s is not available", product.NameEN))
           }
           
           // Check stock
           if product.StockQuantity != nil && *product.StockQuantity < item.Quantity {
               warnings = append(warnings, fmt.Sprintf("Only %d %s available", *product.StockQuantity, product.NameEN))
           }
           
           // Check price changes
           currentPrice := s.calculateItemPrice(product, item.Options)
           if currentPrice != item.Price {
               warnings = append(warnings, fmt.Sprintf("Price of %s has changed", product.NameEN))
           }
       }
       
       return &dto.CartValidationResponse{
           IsValid:  len(errors) == 0,
           Errors:   errors,
           Warnings: warnings,
       }, nil
   }
   ```

6. **Price Calculation**
   ```go
   // internal/modules/cart/services/price.go
   func (s *CartService) calculateItemPrice(product *models.Product, options []SelectedOption) float64 {
       basePrice := product.Price
       if product.DiscountPrice != nil {
           basePrice = *product.DiscountPrice
       }
       
       // Add option price adjustments
       for _, opt := range options {
           for _, val := range opt.SelectedValue {
               basePrice += val.PriceAdjustment
           }
       }
       
       return basePrice
   }
   
   func (s *CartService) calculateCartTotals(cart *models.Cart) (subtotal float64, itemCount int) {
       for _, item := range cart.Items {
           subtotal += item.Subtotal
           itemCount += item.Quantity
       }
       return
   }
   ```

7. **Cart Handlers**
   ```go
   // internal/modules/cart/handlers/cart_handler.go
   func (h *CartHandler) GetCart(c *fiber.Ctx) error
   func (h *CartHandler) AddToCart(c *fiber.Ctx) error
   func (h *CartHandler) UpdateItem(c *fiber.Ctx) error
   func (h *CartHandler) RemoveItem(c *fiber.Ctx) error
   func (h *CartHandler) ClearCart(c *fiber.Ctx) error
   func (h *CartHandler) ValidateCart(c *fiber.Ctx) error
   ```

8. **Store Switching Logic**
   ```go
   // When adding item from different store
   func (s *CartService) AddToCart(userID uuid.UUID, req *dto.AddToCartRequest, lang string) (*dto.CartResponse, error) {
       cart, _ := s.repo.GetOrCreateCart(userID)
       product, _ := s.productRepo.GetProductByID(req.ProductID)
       
       // Check if cart has items from different store
       if cart.StoreID != nil && *cart.StoreID != product.StoreID {
           return nil, errors.New("cannot add items from different store. Clear cart first")
       }
       
       // Set store if first item
       if cart.StoreID == nil {
           cart.StoreID = &product.StoreID
           s.repo.UpdateCart(cart)
       }
       
       // Continue adding item...
   }
   ```

9. **Routes Setup**
   ```go
   // internal/modules/cart/routes.go
   func SetupCartRoutes(app *fiber.App, handler *handlers.CartHandler, authMiddleware fiber.Handler) {
       cart := app.Group("/api/v1/cart", authMiddleware)
       
       cart.Get("/", handler.GetCart)
       cart.Post("/items", handler.AddToCart)
       cart.Put("/items/:id", handler.UpdateItem)
       cart.Delete("/items/:id", handler.RemoveItem)
       cart.Delete("/", handler.ClearCart)
       cart.Get("/validate", handler.ValidateCart)
   }
   ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/cart` | Get user's cart | Yes |
| POST | `/api/v1/cart/items` | Add item to cart | Yes |
| PUT | `/api/v1/cart/items/:id` | Update cart item | Yes |
| DELETE | `/api/v1/cart/items/:id` | Remove cart item | Yes |
| DELETE | `/api/v1/cart` | Clear cart | Yes |
| GET | `/api/v1/cart/validate` | Validate cart before checkout | Yes |

#### Deliverables
- ✅ Cart CRUD operations
- ✅ Add/update/remove items
- ✅ Product options handling
- ✅ Price calculation with options
- ✅ One store per cart enforcement
- ✅ Cart validation before checkout
- ✅ Stock quantity checks
- ✅ Store availability checks

#### Testing Criteria
- Can add items to cart
- Cart totals calculated correctly
- Options affect price correctly
- Cannot add items from different stores
- Cart validates product availability
- Cart validates store status
- Price changes detected
- Stock limitations enforced

---

### Sprint 9: Order Module - Customer Flow (Week 9)

#### Goals
- Implement order placement from cart
- Order history for customers
- Order cancellation
- Reorder functionality
- Order number generation

#### Database Schema

```sql
-- Migration: 000009_create_order_tables.up.sql

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id),
    store_id UUID NOT NULL REFERENCES stores(id),
    driver_id UUID REFERENCES users(id),
    items JSONB NOT NULL,
    subtotal DECIMAL(10, 2) NOT NULL,
    delivery_fee DECIMAL(10, 2) DEFAULT 0.00,
    discount DECIMAL(10, 2) DEFAULT 0.00,
    total DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    payment_status VARCHAR(50) DEFAULT 'pending',
    payment_method VARCHAR(50),
    delivery_address JSONB NOT NULL,
    special_instructions TEXT,
    placed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    accepted_at TIMESTAMP,
    ready_at TIMESTAMP,
    picked_up_at TIMESTAMP,
    delivered_at TIMESTAMP,
    cancelled_at TIMESTAMP,
    cancellation_reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL,
    changed_by UUID REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_store_id ON orders(store_id);
CREATE INDEX idx_orders_driver_id ON orders(driver_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_order_number ON orders(order_number);
CREATE INDEX idx_orders_placed_at ON orders(placed_at);
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
```

#### Tasks

1. **Order Models**
   ```go
   // internal/modules/order/models/order.go
   type Order struct {
       ID                  uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
       OrderNumber         string         `gorm:"uniqueIndex;not null" json:"order_number"`
       UserID              uuid.UUID      `gorm:"not null;index" json:"user_id"`
       StoreID             uuid.UUID      `gorm:"not null;index" json:"store_id"`
       DriverID            *uuid.UUID     `gorm:"index" json:"driver_id,omitempty"`
       Items               datatypes.JSON `gorm:"type:jsonb;not null" json:"items"`
       Subtotal            float64        `gorm:"not null" json:"subtotal"`
       DeliveryFee         float64        `gorm:"default:0.00" json:"delivery_fee"`
       Discount            float64        `gorm:"default:0.00" json:"discount"`
       Total               float64        `gorm:"not null" json:"total"`
       Status              string         `gorm:"not null;default:pending;index" json:"status"`
       PaymentStatus       string         `gorm:"default:pending" json:"payment_status"`
       PaymentMethod       *string        `json:"payment_method,omitempty"`
       DeliveryAddress     datatypes.JSON `gorm:"type:jsonb;not null" json:"delivery_address"`
       SpecialInstructions *string        `json:"special_instructions,omitempty"`
       PlacedAt            time.Time      `gorm:"default:CURRENT_TIMESTAMP;index" json:"placed_at"`
       AcceptedAt          *time.Time     `json:"accepted_at,omitempty"`
       ReadyAt             *time.Time     `json:"ready_at,omitempty"`
       PickedUpAt          *time.Time     `json:"picked_up_at,omitempty"`
       DeliveredAt         *time.Time     `json:"delivered_at,omitempty"`
       CancelledAt         *time.Time     `json:"cancelled_at,omitempty"`
       CancellationReason  *string        `json:"cancellation_reason,omitempty"`
       CreatedAt           time.Time      `json:"created_at"`
       UpdatedAt           time.Time      `json:"updated_at"`
       
       User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
       Store  Store  `gorm:"foreignKey:StoreID" json:"store,omitempty"`
       Driver *User  `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
   }
   
   type OrderStatusHistory struct {
       ID        uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
       OrderID   uuid.UUID  `gorm:"not null;index" json:"order_id"`
       Status    string     `gorm:"not null" json:"status"`
       ChangedBy *uuid.UUID `json:"changed_by,omitempty"`
       Notes     *string    `json:"notes,omitempty"`
       CreatedAt time.Time  `json:"created_at"`
   }
   
   type OrderItem struct {
       ProductID           uuid.UUID        `json:"product_id"`
       ProductName         string           `json:"product_name"`
       ProductImage        *string          `json:"product_image,omitempty"`
       Quantity            int              `json:"quantity"`
       Price               float64          `json:"price"`
       Options             []SelectedOption `json:"options,omitempty"`
       SpecialInstructions *string          `json:"special_instructions,omitempty"`
       Subtotal            float64          `json:"subtotal"`
   }
   
   type DeliveryAddress struct {
       Label        string   `json:"label"`
       AddressLine1 string   `json:"address_line1"`
       AddressLine2 *string  `json:"address_line2,omitempty"`
       City         string   `json:"city"`
       Latitude     float64  `json:"latitude"`
       Longitude    float64  `json:"longitude"`
       Phone        string   `json:"phone"`
   }
   ```

2. **Order DTOs**
   ```go
   // internal/modules/order/dto/order.go
   type CreateOrderRequest struct {
       DeliveryAddressID   string  `json:"delivery_address_id" validate:"required,uuid"`
       PaymentMethod       string  `json:"payment_method" validate:"required,oneof=card wallet cod"`
       SpecialInstructions string  `json:"special_instructions"`
       CouponCode          string  `json:"coupon_code"`
   }
   
   type OrderResponse struct {
       ID                  uuid.UUID           `json:"id"`
       OrderNumber         string              `json:"order_number"`
       Store               StoreBasicInfo      `json:"store"`
       Items               []OrderItem         `json:"items"`
       Subtotal            float64             `json:"subtotal"`
       DeliveryFee         float64             `json:"delivery_fee"`
       Discount            float64             `json:"discount"`
       Total               float64             `json:"total"`
       Status              string              `json:"status"`
       PaymentStatus       string              `json:"payment_status"`
       PaymentMethod       *string             `json:"payment_method,omitempty"`
       DeliveryAddress     DeliveryAddress     `json:"delivery_address"`
       SpecialInstructions *string             `json:"special_instructions,omitempty"`
       Driver              *DriverBasicInfo    `json:"driver,omitempty"`
       PlacedAt            time.Time           `json:"placed_at"`
       EstimatedDelivery   *time.Time          `json:"estimated_delivery,omitempty"`
       DeliveredAt         *time.Time          `json:"delivered_at,omitempty"`
       CanCancel           bool                `json:"can_cancel"`
   }
   
   type ListOrdersQuery struct {
       Page    int    `query:"page" validate:"omitempty,min=1"`
       Limit   int    `query:"limit" validate:"omitempty,min=1,max=100"`
       Status  string `query:"status" validate:"omitempty,oneof=pending accepted preparing ready picked_up on_the_way delivered cancelled"`
       StoreID string `query:"store_id" validate:"omitempty,uuid"`
   }
   
   type CancelOrderRequest struct {
       Reason string `json:"reason" validate:"required,min=5"`
   }
   ```

3. **Order Number Generation**
   ```go
   // internal/pkg/order/order_number.go
   func GenerateOrderNumber() string {
       // Format: ORD-YYYYMMDD-XXXXX
       // Example: ORD-20260301-12345
       timestamp := time.Now().Format("20060102")
       random := rand.Intn(99999)
       return fmt.Sprintf("ORD-%s-%05d", timestamp, random)
   }
   ```

4. **Order Repository**
   ```go
   // internal/modules/order/repository/order_repository.go
   type OrderRepository interface {
       CreateOrder(order *models.Order) error
       GetOrderByID(id uuid.UUID) (*models.Order, error)
       GetOrderByNumber(orderNumber string) (*models.Order, error)
       GetUserOrders(userID uuid.UUID, filters *dto.ListOrdersQuery) ([]*models.Order, int64, error)
       GetStoreOrders(storeID uuid.UUID, filters *dto.ListOrdersQuery) ([]*models.Order, int64, error)
       UpdateOrder(order *models.Order) error
       UpdateOrderStatus(orderID uuid.UUID, status string, changedBy *uuid.UUID) error
       CancelOrder(orderID uuid.UUID, reason string) error
       
       AddStatusHistory(history *models.OrderStatusHistory) error
       GetOrderStatusHistory(orderID uuid.UUID) ([]*models.OrderStatusHistory, error)
   }
   ```

5. **Order Service**
   ```go
   // internal/modules/order/services/order_service.go
   type OrderService interface {
       PlaceOrder(userID uuid.UUID, req *dto.CreateOrderRequest, lang string) (*dto.OrderResponse, error)
       GetOrder(userID, orderID uuid.UUID, lang string) (*dto.OrderResponse, error)
       GetMyOrders(userID uuid.UUID, query *dto.ListOrdersQuery, lang string) ([]*dto.OrderResponse, int64, error)
       CancelOrder(userID, orderID uuid.UUID, req *dto.CancelOrderRequest) error
       ReOrder(userID, orderID uuid.UUID, lang string) (*dto.CartResponse, error)
   }
   ```

6. **Place Order Logic**
   ```go
   // internal/modules/order/services/place_order.go
   func (s *OrderService) PlaceOrder(userID uuid.UUID, req *dto.CreateOrderRequest, lang string) (*dto.OrderResponse, error) {
       // 1. Get and validate cart
       cart, err := s.cartService.GetCart(userID, lang)
       if err != nil || len(cart.Items) == 0 {
           return nil, errors.New("cart is empty")
       }
       
       // 2. Validate cart items (availability, stock, prices)
       validation, err := s.cartService.ValidateCart(userID)
       if err != nil || !validation.IsValid {
           return nil, errors.New("cart validation failed")
       }
       
       // 3. Get delivery address
       address, err := s.addressRepo.GetAddressByID(req.DeliveryAddressID)
       if err != nil {
           return nil, errors.New("invalid delivery address")
       }
       
       // 4. Calculate delivery fee based on distance
       store, _ := s.storeRepo.GetStoreByID(*cart.StoreID)
       distance := geo.CalculateDistance(
           store.Latitude, store.Longitude,
           address.Latitude, address.Longitude,
       )
       
       if distance > store.DeliveryRadius {
           return nil, errors.New("delivery address is out of range")
       }
       
       deliveryFee := store.DeliveryFee
       
       // 5. Check minimum order
       if cart.Subtotal < store.MinimumOrder {
           return nil, fmt.Errorf("minimum order is %.2f", store.MinimumOrder)
       }
       
       // 6. Apply coupon/discount (if any)
       discount := 0.0
       if req.CouponCode != "" {
           discount, _ = s.applyCoupon(req.CouponCode, cart.Subtotal)
       }
       
       // 7. Create order
       order := &models.Order{
           OrderNumber:         GenerateOrderNumber(),
           UserID:              userID,
           StoreID:             *cart.StoreID,
           Items:               convertCartItemsToOrderItems(cart.Items),
           Subtotal:            cart.Subtotal,
           DeliveryFee:         deliveryFee,
           Discount:            discount,
           Total:               cart.Subtotal + deliveryFee - discount,
           Status:              "pending",
           PaymentStatus:       "pending",
           PaymentMethod:       &req.PaymentMethod,
           DeliveryAddress:     convertAddressToJSON(address),
           SpecialInstructions: &req.SpecialInstructions,
           PlacedAt:            time.Now(),
       }
       
       err = s.repo.CreateOrder(order)
       if err != nil {
           return nil, err
       }
       
       // 8. Add status history
       s.repo.AddStatusHistory(&models.OrderStatusHistory{
           OrderID: order.ID,
           Status:  "pending",
       })
       
       // 9. Clear cart
       s.cartService.ClearCart(userID)
       
       // 10. Send notification to store
       s.notificationService.NotifyStore(order.StoreID, "New order received", order.OrderNumber)
       
       // 11. Return order response
       return s.buildOrderResponse(order, lang), nil
   }
   ```

7. **Cancel Order Logic**
   ```go
   // internal/modules/order/services/cancel_order.go
   func (s *OrderService) CancelOrder(userID, orderID uuid.UUID, req *dto.CancelOrderRequest) error {
       order, err := s.repo.GetOrderByID(orderID)
       if err != nil {
           return err
       }
       
       // Verify ownership
       if order.UserID != userID {
           return errors.New("unauthorized")
       }
       
       // Check if cancellation is allowed
       if !s.canCancelOrder(order) {
           return errors.New("order cannot be cancelled at this stage")
       }
       
       // Cancel order
       now := time.Now()
       order.Status = "cancelled"
       order.CancelledAt = &now
       order.CancellationReason = &req.Reason
       
       err = s.repo.UpdateOrder(order)
       if err != nil {
           return err
       }
       
       // Add status history
       s.repo.AddStatusHistory(&models.OrderStatusHistory{
           OrderID:   order.ID,
           Status:    "cancelled",
           ChangedBy: &userID,
           Notes:     &req.Reason,
       })
       
       // Notify store
       s.notificationService.NotifyStore(order.StoreID, "Order cancelled", order.OrderNumber)
       
       // Initiate refund if payment was made
       if order.PaymentStatus == "paid" {
           s.paymentService.InitiateRefund(order.ID)
       }
       
       return nil
   }
   
   func (s *OrderService) canCancelOrder(order *models.Order) bool {
       // Can only cancel if: pending, accepted
       allowedStatuses := []string{"pending", "accepted"}
       for _, status := range allowedStatuses {
           if order.Status == status {
               return true
           }
       }
       return false
   }
   ```

8. **Reorder Logic**
   ```go
   // internal/modules/order/services/reorder.go
   func (s *OrderService) ReOrder(userID, orderID uuid.UUID, lang string) (*dto.CartResponse, error) {
       order, err := s.repo.GetOrderByID(orderID)
       if err != nil {
           return nil, err
       }
       
       if order.UserID != userID {
           return nil, errors.New("unauthorized")
       }
       
       // Clear existing cart
       s.cartService.ClearCart(userID)
       
       // Add order items to cart
       var orderItems []OrderItem
       json.Unmarshal(order.Items, &orderItems)
       
       for _, item := range orderItems {
           // Check if product still exists and is available
           product, err := s.productRepo.GetProductByID(item.ProductID)
           if err != nil || !product.IsAvailable {
               continue // Skip unavailable products
           }
           
           // Add to cart
           s.cartService.AddToCart(userID, &dto.AddToCartRequest{
               ProductID:           item.ProductID.String(),
               Quantity:            item.Quantity,
               Options:             item.Options,
               SpecialInstructions: item.SpecialInstructions,
           }, lang)
       }
       
       return s.cartService.GetCart(userID, lang)
   }
   ```

9. **Order Handlers**
   ```go
   // internal/modules/order/handlers/order_handler.go
   func (h *OrderHandler) PlaceOrder(c *fiber.Ctx) error
   func (h *OrderHandler) GetOrder(c *fiber.Ctx) error
   func (h *OrderHandler) GetMyOrders(c *fiber.Ctx) error
   func (h *OrderHandler) CancelOrder(c *fiber.Ctx) error
   func (h *OrderHandler) ReOrder(c *fiber.Ctx) error
   ```

10. **Routes Setup**
    ```go
    // internal/modules/order/routes.go
    func SetupOrderRoutes(app *fiber.App, handler *handlers.OrderHandler, authMiddleware fiber.Handler) {
        orders := app.Group("/api/v1/orders", authMiddleware)
        
        orders.Post("/", handler.PlaceOrder)
        orders.Get("/", handler.GetMyOrders)
        orders.Get("/:id", handler.GetOrder)
        orders.Post("/:id/cancel", handler.CancelOrder)
        orders.Post("/:id/reorder", handler.ReOrder)
    }
    ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/orders` | Place order | Yes (Customer) |
| GET | `/api/v1/orders` | List my orders | Yes (Customer) |
| GET | `/api/v1/orders/:id` | Get order details | Yes (Customer) |
| POST | `/api/v1/orders/:id/cancel` | Cancel order | Yes (Customer) |
| POST | `/api/v1/orders/:id/reorder` | Reorder (add to cart) | Yes (Customer) |

#### Deliverables
- ✅ Order placement from cart
- ✅ Order validation before placement
- ✅ Delivery fee calculation
- ✅ Distance validation
- ✅ Minimum order check
- ✅ Order number generation
- ✅ Order history for customers
- ✅ Order cancellation
- ✅ Reorder functionality
- ✅ Order status tracking

#### Testing Criteria
- Can place order from cart
- Cart cleared after order placement
- Delivery fee calculated based on distance
- Cannot order beyond delivery radius
- Minimum order enforced
- Order number unique and readable
- Can view order history
- Can cancel order (within limits)
- Reorder adds items to cart
- Out-of-stock items handled in reorder

---

### Sprint 10: Order Module - Store Flow (Week 10)

#### Goals
- Store owners can view incoming orders
- Accept/reject orders
- Update order status (preparing → ready)
- Order statistics for stores
- Real-time order notifications

#### Tasks

1. **Store Order DTOs**
   ```go
   // internal/modules/order/dto/store_order.go
   type StoreOrderResponse struct {
       ID                  uuid.UUID           `json:"id"`
       OrderNumber         string              `json:"order_number"`
       Customer            CustomerBasicInfo   `json:"customer"`
       Items               []OrderItem         `json:"items"`
       Subtotal            float64             `json:"subtotal"`
       DeliveryFee         float64             `json:"delivery_fee"`
       Total               float64             `json:"total"`
       Status              string              `json:"status"`
       PaymentStatus       string              `json:"payment_status"`
       PaymentMethod       *string             `json:"payment_method,omitempty"`
       DeliveryAddress     DeliveryAddress     `json:"delivery_address"`
       SpecialInstructions *string             `json:"special_instructions,omitempty"`
       PlacedAt            time.Time           `json:"placed_at"`
       EstimatedReady      *time.Time          `json:"estimated_ready,omitempty"`
       TimeSincePlaced     string              `json:"time_since_placed"` // "5 minutes ago"
   }
   
   type AcceptOrderRequest struct {
       EstimatedPreparationTime int `json:"estimated_preparation_time" validate:"required,min=5"` // minutes
   }
   
   type RejectOrderRequest struct {
       Reason string `json:"reason" validate:"required,min=5"`
   }
   
   type UpdateOrderStatusRequest struct {
       Status string `json:"status" validate:"required,oneof=preparing ready"`
   }
   
   type OrderStatistics struct {
       Today      DailyStats   `json:"today"`
       ThisWeek   WeeklyStats  `json:"this_week"`
       ThisMonth  MonthlyStats `json:"this_month"`
   }
   
   type DailyStats struct {
       TotalOrders    int     `json:"total_orders"`
       CompletedOrders int    `json:"completed_orders"`
       CancelledOrders int    `json:"cancelled_orders"`
       Revenue         float64 `json:"revenue"`
       AverageOrder    float64 `json:"average_order"`
   }
   ```

2. **Store Order Service**
   ```go
   // internal/modules/order/services/store_order_service.go
   type StoreOrderService interface {
       GetStoreOrders(storeID uuid.UUID, query *dto.ListOrdersQuery, lang string) ([]*dto.StoreOrderResponse, int64, error)
       GetStoreOrder(storeID, orderID uuid.UUID, lang string) (*dto.StoreOrderResponse, error)
       AcceptOrder(storeID, orderID uuid.UUID, req *dto.AcceptOrderRequest) error
       RejectOrder(storeID, orderID uuid.UUID, req *dto.RejectOrderRequest) error
       UpdateOrderStatus(storeID, orderID uuid.UUID, req *dto.UpdateOrderStatusRequest) error
       GetStatistics(storeID uuid.UUID, period string) (*dto.OrderStatistics, error)
   }
   ```

3. **Accept Order Logic**
   ```go
   // internal/modules/order/services/accept_order.go
   func (s *StoreOrderService) AcceptOrder(storeID, orderID uuid.UUID, req *dto.AcceptOrderRequest) error {
       order, err := s.repo.GetOrderByID(orderID)
       if err != nil {
           return err
       }
       
       // Verify ownership
       if order.StoreID != storeID {
           return errors.New("unauthorized")
       }
       
       // Check if order can be accepted
       if order.Status != "pending" {
           return errors.New("order cannot be accepted at this stage")
       }
       
       // Check store availability
       store, _ := s.storeRepo.GetStoreByID(storeID)
       if !store.IsOpen {
           return errors.New("store is closed")
       }
       
       // Update order
       now := time.Now()
       estimatedReady := now.Add(time.Duration(req.EstimatedPreparationTime) * time.Minute)
       
       order.Status = "accepted"
       order.AcceptedAt = &now
       // Store estimated ready time in metadata or separate field
       
       err = s.repo.UpdateOrder(order)
       if err != nil {
           return err
       }
       
       // Add status history
       s.repo.AddStatusHistory(&models.OrderStatusHistory{
           OrderID: order.ID,
           Status:  "accepted",
           Notes:   ptr.String(fmt.Sprintf("Estimated preparation time: %d minutes", req.EstimatedPreparationTime)),
       })
       
       // Notify customer
       s.notificationService.NotifyUser(
           order.UserID,
           "Order Accepted",
           fmt.Sprintf("Your order %s has been accepted and will be ready in %d minutes", order.OrderNumber, req.EstimatedPreparationTime),
       )
       
       // Find nearby drivers (will be implemented in delivery module)
       // s.deliveryService.FindDriversForOrder(order.ID)
       
       return nil
   }
   ```

4. **Reject Order Logic**
   ```go
   // internal/modules/order/services/reject_order.go
   func (s *StoreOrderService) RejectOrder(storeID, orderID uuid.UUID, req *dto.RejectOrderRequest) error {
       order, err := s.repo.GetOrderByID(orderID)
       if err != nil {
           return err
       }
       
       if order.StoreID != storeID {
           return errors.New("unauthorized")
       }
       
       if order.Status != "pending" && order.Status != "accepted" {
           return errors.New("order cannot be rejected at this stage")
       }
       
       // Update order
       now := time.Now()
       order.Status = "cancelled"
       order.CancelledAt = &now
       order.CancellationReason = &req.Reason
       
       err = s.repo.UpdateOrder(order)
       if err != nil {
           return err
       }
       
       // Add status history
       s.repo.AddStatusHistory(&models.OrderStatusHistory{
           OrderID: order.ID,
           Status:  "cancelled",
           Notes:   &req.Reason,
       })
       
       // Notify customer
       s.notificationService.NotifyUser(
           order.UserID,
           "Order Cancelled",
           fmt.Sprintf("Your order %s has been cancelled by the store. Reason: %s", order.OrderNumber, req.Reason),
       )
       
       // Initiate refund
       if order.PaymentStatus == "paid" {
           s.paymentService.InitiateRefund(order.ID)
       }
       
       return nil
   }
   ```

5. **Update Status Logic**
   ```go
   // internal/modules/order/services/update_status.go
   func (s *StoreOrderService) UpdateOrderStatus(storeID, orderID uuid.UUID, req *dto.UpdateOrderStatusRequest) error {
       order, err := s.repo.GetOrderByID(orderID)
       if err != nil {
           return err
       }
       
       if order.StoreID != storeID {
           return errors.New("unauthorized")
       }
       
       // Validate status transition
       if !s.isValidStatusTransition(order.Status, req.Status) {
           return errors.New("invalid status transition")
       }
       
       now := time.Now()
       order.Status = req.Status
       
       switch req.Status {
       case "preparing":
           // Status set when accepted, but can be manually set
       case "ready":
           order.ReadyAt = &now
           // Notify customer and find driver
           s.notificationService.NotifyUser(order.UserID, "Order Ready", "Your order is ready for pickup")
           // s.deliveryService.AssignDriver(order.ID)
       }
       
       err = s.repo.UpdateOrder(order)
       if err != nil {
           return err
       }
       
       s.repo.AddStatusHistory(&models.OrderStatusHistory{
           OrderID: order.ID,
           Status:  req.Status,
       })
       
       return nil
   }
   
   func (s *StoreOrderService) isValidStatusTransition(current, next string) bool {
       validTransitions := map[string][]string{
           "pending":  {"accepted", "cancelled"},
           "accepted": {"preparing", "cancelled"},
           "preparing": {"ready", "cancelled"},
           "ready":    {"picked_up"},
       }
       
       allowed, exists := validTransitions[current]
       if !exists {
           return false
       }
       
       for _, status := range allowed {
           if status == next {
               return true
           }
       }
       return false
   }
   ```

6. **Order Statistics**
   ```go
   // internal/modules/order/services/statistics.go
   func (s *StoreOrderService) GetStatistics(storeID uuid.UUID, period string) (*dto.OrderStatistics, error) {
       var stats dto.OrderStatistics
       
       // Today's stats
       todayStart := time.Now().Truncate(24 * time.Hour)
       stats.Today = s.getStatsForPeriod(storeID, todayStart, time.Now())
       
       // This week's stats
       weekStart := time.Now().AddDate(0, 0, -int(time.Now().Weekday()))
       stats.ThisWeek = s.getStatsForPeriod(storeID, weekStart, time.Now())
       
       // This month's stats
       monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local)
       stats.ThisMonth = s.getStatsForPeriod(storeID, monthStart, time.Now())
       
       return &stats, nil
   }
   
   func (s *StoreOrderService) getStatsForPeriod(storeID uuid.UUID, start, end time.Time) dto.DailyStats {
       var stats dto.DailyStats
       
       // Query orders in period
       orders, _ := s.repo.GetStoreOrdersInPeriod(storeID, start, end)
       
       stats.TotalOrders = len(orders)
       
       for _, order := range orders {
           if order.Status == "delivered" {
               stats.CompletedOrders++
               stats.Revenue += order.Total
           }
           if order.Status == "cancelled" {
               stats.CancelledOrders++
           }
       }
       
       if stats.CompletedOrders > 0 {
           stats.AverageOrder = stats.Revenue / float64(stats.CompletedOrders)
       }
       
       return stats
   }
   ```

7. **Store Order Handlers**
   ```go
   // internal/modules/order/handlers/store_order_handler.go
   func (h *StoreOrderHandler) GetOrders(c *fiber.Ctx) error
   func (h *StoreOrderHandler) GetOrder(c *fiber.Ctx) error
   func (h *StoreOrderHandler) AcceptOrder(c *fiber.Ctx) error
   func (h *StoreOrderHandler) RejectOrder(c *fiber.Ctx) error
   func (h *StoreOrderHandler) UpdateStatus(c *fiber.Ctx) error
   func (h *StoreOrderHandler) GetStatistics(c *fiber.Ctx) error
   ```

8. **Routes Setup**
   ```go
   // Add to internal/modules/order/routes.go
   func SetupStoreOrderRoutes(app *fiber.App, handler *handlers.StoreOrderHandler, authMiddleware fiber.Handler) {
       store := app.Group("/api/v1/store/orders", authMiddleware)
       
       store.Get("/", handler.GetOrders)
       store.Get("/statistics", handler.GetStatistics)
       store.Get("/:id", handler.GetOrder)
       store.Post("/:id/accept", handler.AcceptOrder)
       store.Post("/:id/reject", handler.RejectOrder)
       store.Patch("/:id/status", handler.UpdateStatus)
   }
   ```

#### API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/store/orders` | List store orders | Yes (Store Owner) |
| GET | `/api/v1/store/orders/statistics` | Get order statistics | Yes (Store Owner) |
| GET | `/api/v1/store/orders/:id` | Get order details | Yes (Store Owner) |
| POST | `/api/v1/store/orders/:id/accept` | Accept order | Yes (Store Owner) |
| POST | `/api/v1/store/orders/:id/reject` | Reject order | Yes (Store Owner) |
| PATCH | `/api/v1/store/orders/:id/status` | Update order status | Yes (Store Owner) |

#### Deliverables
- ✅ Store order listing
- ✅ Order accept/reject functionality
- ✅ Order status updates
- ✅ Status transition validation
- ✅ Order statistics (daily/weekly/monthly)
- ✅ Customer notifications on status changes
- ✅ Refund initiation on rejection

#### Testing Criteria
- Store can view only their orders
- Can accept pending orders
- Can reject orders with reason
- Status transitions validated
- Customer notified on accept/reject
- Statistics calculated correctly
- Orders sorted by time (newest first)
- Cannot accept orders when store is closed

---

*I'll create a third file for the remaining sprints (11-21). Would you like me to continue?*
