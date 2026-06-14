# SneakFeet Backend — Implementation Plan

**Date:** 2026-06-14
**Author:** Planner Agent
**Based on spec:** `docs/superpowers/specs/2026-06-14-sneakfeet-backend-design.md`
**Status:** Awaiting Approval

---

## Summary Table

| Phase | Name | Tasks |
|-------|------|-------|
| 1 | Project Initialization | 4 |
| 2 | Domain Layer | 8 |
| 3 | Ports / Interfaces | 2 |
| 4 | In-Memory Repositories | 6 |
| 5 | Application Services | 7 |
| 6 | HTTP Handlers | 6 |
| 7 | Middleware | 2 |
| 8 | Router | 1 |
| 9 | Seeder | 1 |
| 10 | Main Entry Point | 1 |
| 11 | Build Verification | 1 |
| **Total** | | **39** |

---

## Phase 1 — Project Initialization

> Goal: Set up `go.mod`, directory skeleton, and shared utilities so all subsequent phases have a working module to import from.

---

### P1-001 — Initialize Go module

- **File:** `sneakfeet/go.mod`
- **Implement:**
  - Run `go mod init sneakfeet` inside the `sneakfeet/` project root
  - Module name must be `sneakfeet` (all internal imports will use this prefix)
- **Depends on:** _(none)_

---

### P1-002 — Create full directory skeleton

- **Files (directories only, no code):**
  ```
  sneakfeet/cmd/
  sneakfeet/internal/domain/
  sneakfeet/internal/ports/
  sneakfeet/internal/application/
  sneakfeet/internal/adapters/repository/
  sneakfeet/internal/adapters/http/middleware/
  sneakfeet/internal/adapters/http/handler/
  sneakfeet/internal/infrastructure/store/
  sneakfeet/pkg/jwt/
  sneakfeet/pkg/response/
  sneakfeet/seed/
  ```
- **Implement:** Create each directory (e.g., with `.gitkeep` or empty placeholder) so the Go toolchain can resolve packages.
- **Depends on:** P1-001

---

### P1-003 — Add third-party dependencies to go.mod

- **File:** `sneakfeet/go.mod` (and `sneakfeet/go.sum`)
- **Implement:** `go get` the following packages so they appear in `go.mod`:
  - `github.com/gin-gonic/gin` — HTTP framework
  - `github.com/golang-jwt/jwt/v5` — JWT HS256
  - `golang.org/x/crypto` — bcrypt password hashing
  - `github.com/google/uuid` — UUID v4 generation
- **Depends on:** P1-001

---

### P1-004 — Create shared response helper package

- **File:** `sneakfeet/pkg/response/response.go`
- **Implement:**
  - `SuccessResponse(data any, message string) gin.H` returning `{"success": true, "data": data, "message": message}`
  - `PaginatedResponse(data any, total, page, limit int) gin.H` adding `meta` key with `total`, `page`, `limit`, `total_pages`
  - `ErrorResponse(code string, message string) gin.H` returning `{"success": false, "error": {"code": code, "message": message}}`
  - Error code string constants in same file:
    - `ErrAuthInvalidCredentials = "AUTH_INVALID_CREDENTIALS"`
    - `ErrAuthEmailTaken = "AUTH_EMAIL_TAKEN"`
    - `ErrAuthUnauthorized = "AUTH_UNAUTHORIZED"`
    - `ErrProductNotFound = "PRODUCT_NOT_FOUND"`
    - `ErrVariantOutOfStock = "VARIANT_OUT_OF_STOCK"`
    - `ErrVariantNotFound = "VARIANT_NOT_FOUND"`
    - `ErrCartItemNotFound = "CART_ITEM_NOT_FOUND"`
    - `ErrOrderNotFound = "ORDER_NOT_FOUND"`
    - `ErrOrderCannotCancel = "ORDER_CANNOT_CANCEL"`
    - `ErrOrderAlreadyPaid = "ORDER_ALREADY_PAID"`
    - `ErrReviewAlreadySubmitted = "REVIEW_ALREADY_SUBMITTED"`
    - `ErrReviewNoDeliveredOrder = "REVIEW_NO_DELIVERED_ORDER"`
    - `ErrValidation = "VALIDATION_ERROR"`
- **Depends on:** P1-002, P1-003

---

## Phase 2 — Domain Layer

> Goal: Define all pure Go structs for core entities. Zero external dependencies. These are the source of truth for field names and types used everywhere else.

---

### P2-001 — Create User domain entity

- **File:** `sneakfeet/internal/domain/user.go`
- **Implement:**
  ```go
  package domain

  import "time"

  type User struct {
      ID           string
      Name         string
      Email        string    // must be unique
      PasswordHash string    // bcrypt hash, never plain text
      Role         string    // always "customer"
      CreatedAt    time.Time
  }
  ```
- **Depends on:** P1-002

---

### P2-002 — Create Category domain entity

- **File:** `sneakfeet/internal/domain/category.go`
- **Implement:**
  ```go
  package domain

  type Category struct {
      ID   string
      Name string  // "Running" | "Casual" | "Sport" | "Limited Edition"
      Slug string  // "running" | "casual" | "sport" | "limited-edition"
  }
  ```
- **Depends on:** P1-002

---

### P2-003 — Create Product and ProductVariant domain entities

- **File:** `sneakfeet/internal/domain/product.go`
- **Implement:**
  ```go
  package domain

  import "time"

  type Product struct {
      ID          string
      Name        string
      Description string
      Brand       string    // always "SneakFeet"
      Category    string    // matches Category.Name
      Price       float64
      Images      []string  // image URLs (strings only, no upload)
      IsFeatured  bool
      CreatedAt   time.Time
  }

  type ProductVariant struct {
      ID        string
      ProductID string
      Size      string  // "38"|"39"|"40"|"41"|"42"|"43"|"44"
      Color     string  // e.g. "Black"|"White"|"Red"
      Stock     int
      SKU       string  // e.g. "SNKFT-001-42-BLK"
  }
  ```
- **Depends on:** P1-002

---

### P2-004 — Create Cart and CartItem domain entities

- **File:** `sneakfeet/internal/domain/cart.go`
- **Implement:**
  ```go
  package domain

  type Cart struct {
      ID     string
      UserID string  // one cart per user
  }

  type CartItem struct {
      ID        string
      CartID    string
      VariantID string  // references ProductVariant.ID
      Quantity  int
  }
  ```
- **Depends on:** P1-002

---

### P2-005 — Create Wishlist and WishlistItem domain entities

- **File:** `sneakfeet/internal/domain/wishlist.go`
- **Implement:**
  ```go
  package domain

  type Wishlist struct {
      ID     string
      UserID string
  }

  type WishlistItem struct {
      ID         string
      WishlistID string
      ProductID  string  // tracks product, not specific variant
  }
  ```
- **Depends on:** P1-002

---

### P2-006 — Create Order and OrderItem domain entities

- **File:** `sneakfeet/internal/domain/order.go`
- **Implement:**
  ```go
  package domain

  import "time"

  // Valid statuses: "pending" | "paid" | "shipped" | "delivered" | "cancelled"
  type Order struct {
      ID         string
      UserID     string
      Status     string
      TotalPrice float64
      CreatedAt  time.Time
      UpdatedAt  time.Time
  }

  type OrderItem struct {
      ID        string
      OrderID   string
      VariantID string
      Quantity  int
      Price     float64   // price snapshot at time of order
  }
  ```
- **Depends on:** P1-002

---

### P2-007 — Create Review domain entity

- **File:** `sneakfeet/internal/domain/review.go`
- **Implement:**
  ```go
  package domain

  import "time"

  type Review struct {
      ID        string
      UserID    string
      ProductID string
      OrderID   string    // must reference a delivered order
      Rating    int       // 1 to 5 inclusive
      Comment   string
      CreatedAt time.Time
  }
  ```
- **Depends on:** P1-002

---

### P2-008 — Create shared in-memory store

- **File:** `sneakfeet/internal/infrastructure/store/memory_store.go`
- **Implement:**
  - `MemoryStore` struct with a single embedded `sync.RWMutex` and maps for every entity:
    - `Users map[string]*domain.User`
    - `Products map[string]*domain.Product`
    - `Variants map[string]*domain.ProductVariant`
    - `Categories map[string]*domain.Category`
    - `Carts map[string]*domain.Cart`
    - `CartItems map[string]*domain.CartItem`
    - `Wishlists map[string]*domain.Wishlist`
    - `WishlistItems map[string]*domain.WishlistItem`
    - `Orders map[string]*domain.Order`
    - `OrderItems map[string]*domain.OrderItem`
    - `Reviews map[string]*domain.Review`
  - `NewMemoryStore() *MemoryStore` constructor that initializes all maps to empty non-nil maps
- **Depends on:** P2-001, P2-002, P2-003, P2-004, P2-005, P2-006, P2-007

---

## Phase 3 — Ports / Interfaces

> Goal: Define Go interface contracts for repositories and services so that the application layer has no concrete dependencies on adapters.

---

### P3-001 — Define repository interfaces

- **File:** `sneakfeet/internal/ports/repository.go`
- **Implement** one interface per entity plus the `ProductFilter` struct:

  ```go
  type ProductFilter struct {
      Category string
      Color    string
      Size     string
      MinPrice float64
      MaxPrice float64
      Search   string
      Page     int
      Limit    int
  }
  ```

  **UserRepository**
  - `Create(user *domain.User) error`
  - `FindByID(id string) (*domain.User, error)`
  - `FindByEmail(email string) (*domain.User, error)`
  - `Update(user *domain.User) error`

  **ProductRepository**
  - `Create(p *domain.Product) error`
  - `FindByID(id string) (*domain.Product, error)`
  - `FindAll(filter ProductFilter) ([]*domain.Product, int, error)`
  - `FindFeatured() ([]*domain.Product, error)`
  - `FindByCategorySlug(slug string) ([]*domain.Product, error)`

  **VariantRepository**
  - `Create(v *domain.ProductVariant) error`
  - `FindByID(id string) (*domain.ProductVariant, error)`
  - `FindByProductID(productID string) ([]*domain.ProductVariant, error)`
  - `UpdateStock(variantID string, delta int) error`

  **CategoryRepository**
  - `Create(c *domain.Category) error`
  - `FindAll() ([]*domain.Category, error)`
  - `FindBySlug(slug string) (*domain.Category, error)`

  **CartRepository**
  - `FindByUserID(userID string) (*domain.Cart, error)`
  - `Create(cart *domain.Cart) error`
  - `AddItem(item *domain.CartItem) error`
  - `FindItem(itemID string) (*domain.CartItem, error)`
  - `FindItemsByCartID(cartID string) ([]*domain.CartItem, error)`
  - `UpdateItem(item *domain.CartItem) error`
  - `DeleteItem(itemID string) error`
  - `ClearCart(cartID string) error`

  **WishlistRepository**
  - `FindByUserID(userID string) (*domain.Wishlist, error)`
  - `Create(w *domain.Wishlist) error`
  - `AddItem(item *domain.WishlistItem) error`
  - `FindItem(itemID string) (*domain.WishlistItem, error)`
  - `FindItemsByWishlistID(wishlistID string) ([]*domain.WishlistItem, error)`
  - `DeleteItem(itemID string) error`

  **OrderRepository**
  - `Create(order *domain.Order) error`
  - `FindByID(id string) (*domain.Order, error)`
  - `FindByUserID(userID string) ([]*domain.Order, error)`
  - `UpdateStatus(orderID, status string) error`
  - `AddItem(item *domain.OrderItem) error`
  - `FindItemsByOrderID(orderID string) ([]*domain.OrderItem, error)`

  **ReviewRepository**
  - `Create(r *domain.Review) error`
  - `FindByID(id string) (*domain.Review, error)`
  - `FindByProductID(productID string) ([]*domain.Review, error)`
  - `FindByUserAndProduct(userID, productID string) (*domain.Review, error)`
  - `Delete(id string) error`
  - `FindDeliveredOrderForUserProduct(userID, productID string) (*domain.Order, error)`

- **Depends on:** P2-001, P2-002, P2-003, P2-004, P2-005, P2-006, P2-007

---

### P3-002 — Define service interfaces

- **File:** `sneakfeet/internal/ports/service.go`
- **Implement** one interface per service:

  **UserService**
  - `Register(name, email, password string) (*domain.User, error)`
  - `Login(email, password string) (string, *domain.User, error)` — returns (JWT token, user, error)
  - `GetProfile(userID string) (*domain.User, error)`
  - `UpdateProfile(userID, name, email string) (*domain.User, error)`
  - `ChangePassword(userID, oldPassword, newPassword string) error`

  **ProductService**
  - `ListProducts(filter ProductFilter) ([]*domain.Product, int, error)`
  - `GetFeatured() ([]*domain.Product, error)`
  - `GetByID(id string) (*domain.Product, error)`
  - `GetVariants(productID string) ([]*domain.ProductVariant, error)`
  - `GetCategories() ([]*domain.Category, error)`
  - `GetProductsByCategory(slug string) ([]*domain.Product, error)`

  **CartService**
  - `GetCart(userID string) (*domain.Cart, []*domain.CartItem, error)`
  - `AddItem(userID, variantID string, quantity int) (*domain.CartItem, error)`
  - `UpdateItem(userID, itemID string, quantity int) (*domain.CartItem, error)`
  - `RemoveItem(userID, itemID string) error`
  - `ClearCart(userID string) error`

  **WishlistService**
  - `GetWishlist(userID string) (*domain.Wishlist, []*domain.WishlistItem, error)`
  - `AddItem(userID, productID string) (*domain.WishlistItem, error)`
  - `RemoveItem(userID, itemID string) error`

  **OrderService**
  - `ListOrders(userID string) ([]*domain.Order, error)`
  - `GetOrder(userID, orderID string) (*domain.Order, []*domain.OrderItem, error)`
  - `Checkout(userID string) (*domain.Order, error)`
  - `Pay(userID, orderID string) (*domain.Order, error)`
  - `CancelOrder(userID, orderID string) (*domain.Order, error)`

  **ReviewService**
  - `GetReviews(productID string) ([]*domain.Review, error)`
  - `SubmitReview(userID, productID, orderID string, rating int, comment string) (*domain.Review, error)`
  - `DeleteReview(userID, reviewID string) error`

- **Depends on:** P3-001

---

## Phase 4 — In-Memory Repositories

> Goal: Implement every repository interface using the shared `MemoryStore` (maps + `sync.RWMutex`). No business logic here — only CRUD and filtering.

---

### P4-001 — Implement UserRepository

- **File:** `sneakfeet/internal/adapters/repository/user_repo.go`
- **Implement:** `InMemoryUserRepository` struct with field `store *store.MemoryStore` satisfying `ports.UserRepository`
  - `Create` — Lock store, write to `store.Users[user.ID]`, Unlock
  - `FindByID` — RLock, lookup by key; return `errors.New("user not found")` if missing
  - `FindByEmail` — RLock, iterate `store.Users`, match on `Email` field
  - `Update` — Lock, overwrite `store.Users[user.ID]`
  - Constructor: `NewUserRepository(store *store.MemoryStore) ports.UserRepository`
- **Depends on:** P2-008, P3-001

---

### P4-002 — Implement ProductRepository and VariantRepository

- **File:** `sneakfeet/internal/adapters/repository/product_repo.go`
- **Implement:**

  `InMemoryProductRepository` satisfying `ports.ProductRepository`
  - `Create` — write to `store.Products`
  - `FindByID` — lookup; return error if missing
  - `FindAll(filter)` — iterate all products; apply filters:
    - `Category`: exact match on `product.Category` (case-insensitive)
    - `Search`: substring match on `product.Name` or `product.Description`
    - `MinPrice`/`MaxPrice`: range check; skip bound if value is 0
    - `Color`/`Size`: load variants for product from `store.Variants`; include product only if at least one variant matches color AND size
    - After filtering: record `total`; apply `page`/`limit` slicing; return `(slice, total, nil)`
  - `FindFeatured` — filter `IsFeatured == true`; return all matches
  - `FindByCategorySlug(slug)` — find Category by slug in `store.Categories`; then filter products by `product.Category == category.Name`
  - Constructor: `NewProductRepository(store *store.MemoryStore) ports.ProductRepository`

  `InMemoryVariantRepository` satisfying `ports.VariantRepository`
  - `Create` — write to `store.Variants`
  - `FindByID` — lookup; return error if missing
  - `FindByProductID` — iterate `store.Variants`, filter by `ProductID`
  - `UpdateStock(variantID, delta)` — Lock; `store.Variants[variantID].Stock += delta`; if result < 0: rollback and return `VARIANT_OUT_OF_STOCK` error
  - Constructor: `NewVariantRepository(store *store.MemoryStore) ports.VariantRepository`

- **Depends on:** P2-008, P3-001

---

### P4-003 — Implement CategoryRepository

- **File:** `sneakfeet/internal/adapters/repository/category_repo.go`
- **Implement:** `InMemoryCategoryRepository` satisfying `ports.CategoryRepository`
  - `Create` — write to `store.Categories`
  - `FindAll` — return all values as sorted slice (sort by Name)
  - `FindBySlug` — iterate, match `Slug` field; return error if missing
  - Constructor: `NewCategoryRepository(store *store.MemoryStore) ports.CategoryRepository`
- **Depends on:** P2-008, P3-001

---

### P4-004 — Implement CartRepository

- **File:** `sneakfeet/internal/adapters/repository/cart_repo.go`
- **Implement:** `InMemoryCartRepository` satisfying `ports.CartRepository`
  - `FindByUserID` — iterate `store.Carts`, match `UserID`
  - `Create` — write to `store.Carts`
  - `AddItem` — write to `store.CartItems`
  - `FindItem` — lookup `store.CartItems[itemID]`; return error if missing
  - `FindItemsByCartID` — iterate `store.CartItems`, filter by `CartID`
  - `UpdateItem` — overwrite `store.CartItems[item.ID]`
  - `DeleteItem` — delete `store.CartItems[itemID]`
  - `ClearCart(cartID)` — delete all items where `item.CartID == cartID`
  - Constructor: `NewCartRepository(store *store.MemoryStore) ports.CartRepository`
- **Depends on:** P2-008, P3-001

---

### P4-005 — Implement WishlistRepository

- **File:** `sneakfeet/internal/adapters/repository/wishlist_repo.go`
- **Implement:** `InMemoryWishlistRepository` satisfying `ports.WishlistRepository`
  - `FindByUserID` — iterate `store.Wishlists`, match `UserID`
  - `Create` — write to `store.Wishlists`
  - `AddItem` — write to `store.WishlistItems`
  - `FindItem` — lookup `store.WishlistItems[itemID]`; return error if missing
  - `FindItemsByWishlistID` — iterate `store.WishlistItems`, filter by `WishlistID`
  - `DeleteItem` — delete `store.WishlistItems[itemID]`
  - Constructor: `NewWishlistRepository(store *store.MemoryStore) ports.WishlistRepository`
- **Depends on:** P2-008, P3-001

---

### P4-006 — Implement OrderRepository and ReviewRepository

- **File:** `sneakfeet/internal/adapters/repository/order_repo.go`
- **Implement:** `InMemoryOrderRepository` satisfying `ports.OrderRepository`
  - `Create` — write to `store.Orders`
  - `FindByID` — lookup; return error if missing
  - `FindByUserID` — iterate, filter by `UserID`
  - `UpdateStatus(orderID, status)` — Lock; update `Status` and `UpdatedAt = time.Now()`
  - `AddItem` — write to `store.OrderItems`
  - `FindItemsByOrderID` — iterate `store.OrderItems`, filter by `OrderID`
  - Constructor: `NewOrderRepository(store *store.MemoryStore) ports.OrderRepository`

- **File:** `sneakfeet/internal/adapters/repository/review_repo.go`
- **Implement:** `InMemoryReviewRepository` satisfying `ports.ReviewRepository`
  - `Create` — write to `store.Reviews`
  - `FindByID` — lookup; return error if missing
  - `FindByProductID` — iterate, filter by `ProductID`
  - `FindByUserAndProduct` — iterate, match both `UserID` and `ProductID`; return nil (not error) if not found
  - `Delete` — delete `store.Reviews[id]`
  - `FindDeliveredOrderForUserProduct(userID, productID)`:
    1. Iterate `store.Orders`; collect orders where `UserID == userID && Status == "delivered"`
    2. For each such order: iterate `store.OrderItems` where `OrderID == order.ID`; for each item: lookup `store.Variants[item.VariantID]`; if `variant.ProductID == productID` return the order
    3. Return nil if none found (caller converts nil to `REVIEW_NO_DELIVERED_ORDER` error)
  - Constructor: `NewReviewRepository(store *store.MemoryStore) ports.ReviewRepository`

- **Depends on:** P2-008, P3-001

---

## Phase 5 — Application Services

> Goal: Implement all business logic and validation. Services depend only on port interfaces (no concrete repos, no Gin).

---

### P5-001 — Implement JWT helper package

- **File:** `sneakfeet/pkg/jwt/jwt.go`
- **Implement:**
  - Custom `Claims` struct embedding `jwt.RegisteredClaims` plus fields `UserID string json:"user_id"`, `Email string json:"email"`, `Role string json:"role"`
  - `GenerateToken(userID, email, role, secret string, expiry time.Duration) (string, error)` — create `Claims`, sign with `jwt.SigningMethodHS256`, return token string
  - `ParseToken(tokenString, secret string) (*Claims, error)` — parse and validate signature + expiry; return `*Claims` or error
- **Depends on:** P1-003

---

### P5-002 — Implement UserService

- **File:** `sneakfeet/internal/application/user_service.go`
- **Implement:** `UserServiceImpl` struct with fields:
  - `userRepo ports.UserRepository`
  - `cartRepo ports.CartRepository`
  - `wishlistRepo ports.WishlistRepository`
  - `jwtSecret string`

  Constructor: `NewUserService(userRepo, cartRepo, wishlistRepo, jwtSecret) ports.UserService`

  **Register(name, email, password):**
  1. Validate: `name` not empty, `email` contains `@`, `len(password) >= 8` → return `VALIDATION_ERROR` error on failure
  2. `userRepo.FindByEmail(email)` → if found → return `AUTH_EMAIL_TAKEN` error
  3. `bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)`
  4. Create `domain.User{ID: uuid.NewString(), Role: "customer", CreatedAt: time.Now(), ...}`
  5. `userRepo.Create(user)`
  6. `cartRepo.Create(&domain.Cart{ID: uuid.NewString(), UserID: user.ID})`
  7. `wishlistRepo.Create(&domain.Wishlist{ID: uuid.NewString(), UserID: user.ID})`
  8. Return user (caller must omit `PasswordHash` from JSON response)

  **Login(email, password):**
  1. `userRepo.FindByEmail(email)` → error → return `AUTH_INVALID_CREDENTIALS`
  2. `bcrypt.CompareHashAndPassword(user.PasswordHash, password)` → mismatch → return `AUTH_INVALID_CREDENTIALS`
  3. `pkg/jwt.GenerateToken(user.ID, user.Email, user.Role, jwtSecret, 24*time.Hour)`
  4. Return `(token, user, nil)`

  **GetProfile(userID):**
  - `userRepo.FindByID(userID)` → return user or error

  **UpdateProfile(userID, name, email):**
  1. `userRepo.FindByID(userID)` → get current user
  2. Validate name not empty, email has `@`
  3. If `email != user.Email`: `userRepo.FindByEmail(email)` → if found → return `AUTH_EMAIL_TAKEN`
  4. Update fields; `userRepo.Update(user)`; return updated user

  **ChangePassword(userID, oldPassword, newPassword):**
  1. `userRepo.FindByID(userID)`
  2. `bcrypt.CompareHashAndPassword(user.PasswordHash, oldPassword)` → mismatch → return `AUTH_INVALID_CREDENTIALS`
  3. Validate `len(newPassword) >= 8` → return `VALIDATION_ERROR`
  4. Hash; update `PasswordHash`; `userRepo.Update(user)`

- **Depends on:** P3-002, P4-001, P4-004, P4-005, P5-001

---

### P5-003 — Implement ProductService

- **File:** `sneakfeet/internal/application/product_service.go`
- **Implement:** `ProductServiceImpl` with fields `productRepo ports.ProductRepository`, `variantRepo ports.VariantRepository`, `categoryRepo ports.CategoryRepository`

  Constructor: `NewProductService(productRepo, variantRepo, categoryRepo) ports.ProductService`

  **ListProducts(filter):** delegate to `productRepo.FindAll(filter)` → return `(products, total, nil)`

  **GetFeatured():** delegate to `productRepo.FindFeatured()`

  **GetByID(id):**
  - `productRepo.FindByID(id)` → if error → wrap with `PRODUCT_NOT_FOUND` message

  **GetVariants(productID):**
  1. Call `GetByID(productID)` to confirm product exists → propagate `PRODUCT_NOT_FOUND`
  2. `variantRepo.FindByProductID(productID)`

  **GetCategories():** `categoryRepo.FindAll()`

  **GetProductsByCategory(slug):**
  1. `categoryRepo.FindBySlug(slug)` → if error → return 404-style error
  2. `productRepo.FindByCategorySlug(slug)`

- **Depends on:** P3-002, P4-002, P4-003

---

### P5-004 — Implement CartService

- **File:** `sneakfeet/internal/application/cart_service.go`
- **Implement:** `CartServiceImpl` with fields `cartRepo ports.CartRepository`, `variantRepo ports.VariantRepository`

  Constructor: `NewCartService(cartRepo, variantRepo) ports.CartService`

  **GetCart(userID):**
  - `cartRepo.FindByUserID(userID)` → get cart
  - `cartRepo.FindItemsByCartID(cart.ID)` → return `(cart, items, nil)`

  **AddItem(userID, variantID, quantity):**
  1. `variantRepo.FindByID(variantID)` → error → `VARIANT_NOT_FOUND`
  2. `variant.Stock >= quantity` check → return `VARIANT_OUT_OF_STOCK` error if false
  3. `cartRepo.FindByUserID(userID)` → get cart
  4. `cartRepo.FindItemsByCartID(cart.ID)` → check if item with same `VariantID` exists
  5. If exists → increment quantity (`cartRepo.UpdateItem`); return existing item
  6. Else → create new `domain.CartItem{ID: uuid, CartID: cart.ID, VariantID, Quantity}`; `cartRepo.AddItem`

  **UpdateItem(userID, itemID, quantity):**
  1. `cartRepo.FindItem(itemID)` → error → `CART_ITEM_NOT_FOUND`
  2. Get user's cart; validate `item.CartID == cart.ID` → return `CART_ITEM_NOT_FOUND` if mismatch
  3. If `quantity == 0` → delegate to `RemoveItem(userID, itemID)`; return nil
  4. `variantRepo.FindByID(item.VariantID)` → check `variant.Stock >= quantity` → `VARIANT_OUT_OF_STOCK`
  5. `item.Quantity = quantity`; `cartRepo.UpdateItem(item)`; return updated item

  **RemoveItem(userID, itemID):**
  1. `cartRepo.FindItem(itemID)` → error → `CART_ITEM_NOT_FOUND`
  2. Validate ownership (cartID match)
  3. `cartRepo.DeleteItem(itemID)`

  **ClearCart(userID):**
  1. `cartRepo.FindByUserID(userID)` → get cart
  2. `cartRepo.ClearCart(cart.ID)`

- **Depends on:** P3-002, P4-004, P4-002

---

### P5-005 — Implement WishlistService

- **File:** `sneakfeet/internal/application/wishlist_service.go`
- **Implement:** `WishlistServiceImpl` with fields `wishlistRepo ports.WishlistRepository`, `productRepo ports.ProductRepository`

  Constructor: `NewWishlistService(wishlistRepo, productRepo) ports.WishlistService`

  **GetWishlist(userID):**
  - `wishlistRepo.FindByUserID(userID)` → get wishlist
  - `wishlistRepo.FindItemsByWishlistID(wishlist.ID)` → return `(wishlist, items, nil)`

  **AddItem(userID, productID):**
  1. `productRepo.FindByID(productID)` → error → `PRODUCT_NOT_FOUND`
  2. `wishlistRepo.FindByUserID(userID)` → get wishlist
  3. `wishlistRepo.FindItemsByWishlistID(wishlist.ID)` → check if `productID` already present → if yes, return existing item (idempotent, no duplicate error)
  4. Create `domain.WishlistItem{ID: uuid, WishlistID: wishlist.ID, ProductID}`; `wishlistRepo.AddItem`; return item

  **RemoveItem(userID, itemID):**
  1. `wishlistRepo.FindItem(itemID)` → error → return 404 error
  2. Get user wishlist; validate `item.WishlistID == wishlist.ID` → return 403 error if mismatch
  3. `wishlistRepo.DeleteItem(itemID)`

- **Depends on:** P3-002, P4-005, P4-002

---

### P5-006 — Implement OrderService

- **File:** `sneakfeet/internal/application/order_service.go`
- **Implement:** `OrderServiceImpl` with fields `orderRepo ports.OrderRepository`, `cartRepo ports.CartRepository`, `variantRepo ports.VariantRepository`, `productRepo ports.ProductRepository`

  Constructor: `NewOrderService(orderRepo, cartRepo, variantRepo, productRepo) ports.OrderService`

  **ListOrders(userID):** `orderRepo.FindByUserID(userID)`

  **GetOrder(userID, orderID):**
  1. `orderRepo.FindByID(orderID)` → error → `ORDER_NOT_FOUND`
  2. `order.UserID != userID` → return 403 error
  3. `orderRepo.FindItemsByOrderID(orderID)` → return `(order, items, nil)`

  **Checkout(userID):**
  1. `cartRepo.FindByUserID(userID)` → get cart
  2. `cartRepo.FindItemsByCartID(cart.ID)` → if empty → return 400 error ("Cart is empty")
  3. Pre-validate all items (do NOT deduct stock yet):
     - For each cart item: `variantRepo.FindByID(item.VariantID)` → error → `VARIANT_NOT_FOUND`
     - `variant.Stock < item.Quantity` → return `VARIANT_OUT_OF_STOCK`
  4. Look up product for each variant to get price snapshot
  5. Calculate `totalPrice = sum(product.Price * item.Quantity)`
  6. Create `domain.Order{ID: uuid, UserID, Status: "pending", TotalPrice, CreatedAt: now, UpdatedAt: now}`; `orderRepo.Create(order)`
  7. For each cart item:
     - Create `domain.OrderItem{ID: uuid, OrderID: order.ID, VariantID, Quantity, Price: product.Price}`; `orderRepo.AddItem`
     - `variantRepo.UpdateStock(item.VariantID, -item.Quantity)` — deduct stock
  8. `cartRepo.ClearCart(cart.ID)` — empty cart
  9. Return created order

  **Pay(userID, orderID):**
  1. `GetOrder(userID, orderID)` → validate ownership
  2. If `order.Status != "pending"` → return `ORDER_ALREADY_PAID` error
  3. `orderRepo.UpdateStatus(orderID, "paid")` → return updated order

  **CancelOrder(userID, orderID):**
  1. `GetOrder(userID, orderID)` → validate ownership
  2. If `order.Status != "pending" && order.Status != "paid"` → return `ORDER_CANNOT_CANCEL` error
  3. `orderRepo.FindItemsByOrderID(orderID)` → for each item: `variantRepo.UpdateStock(item.VariantID, +item.Quantity)` — restore stock
  4. `orderRepo.UpdateStatus(orderID, "cancelled")` → return updated order

- **Depends on:** P3-002, P4-006, P4-004, P4-002

---

### P5-007 — Implement ReviewService

- **File:** `sneakfeet/internal/application/review_service.go`
- **Implement:** `ReviewServiceImpl` with fields `reviewRepo ports.ReviewRepository`, `orderRepo ports.OrderRepository`, `variantRepo ports.VariantRepository`

  Constructor: `NewReviewService(reviewRepo, orderRepo, variantRepo) ports.ReviewService`

  **GetReviews(productID):** `reviewRepo.FindByProductID(productID)` → return slice (empty slice ok)

  **SubmitReview(userID, productID, orderID, rating, comment):**
  1. Validate `rating >= 1 && rating <= 5` → return `VALIDATION_ERROR` error
  2. `reviewRepo.FindByUserAndProduct(userID, productID)` → if result non-nil → return `REVIEW_ALREADY_SUBMITTED` error
  3. `reviewRepo.FindDeliveredOrderForUserProduct(userID, productID)` → if nil → return `REVIEW_NO_DELIVERED_ORDER` error
  4. Create `domain.Review{ID: uuid, UserID, ProductID, OrderID, Rating, Comment, CreatedAt: now}`
  5. `reviewRepo.Create(review)` → return review

  **DeleteReview(userID, reviewID):**
  1. `reviewRepo.FindByID(reviewID)` → error → return 404 error
  2. `review.UserID != userID` → return 403 error
  3. `reviewRepo.Delete(reviewID)`

- **Depends on:** P3-002, P4-006

---

## Phase 6 — HTTP Handlers

> Goal: Implement Gin handler functions per resource. Handlers parse HTTP input, call the appropriate service method, and write the JSON response using the response helper package.

---

### P6-001 — Implement UserHandler (Auth endpoints)

- **File:** `sneakfeet/internal/adapters/http/handler/user_handler.go`
- **Implement:** `UserHandler` struct with field `userService ports.UserService`
  - Constructor: `NewUserHandler(userService) *UserHandler`

  **POST `/auth/register`** → `Register(c *gin.Context)`
  - Bind JSON `{ name, email, password }`; bad bind → 400 `VALIDATION_ERROR`
  - `userService.Register(name, email, password)` → on success: 201 with user object (exclude `PasswordHash` from JSON — use a response DTO struct)
  - Error mapping: `AUTH_EMAIL_TAKEN` → 409, `VALIDATION_ERROR` → 400

  **POST `/auth/login`** → `Login(c *gin.Context)`
  - Bind JSON `{ email, password }`
  - `userService.Login` → 200 `{ token, user }`
  - Error mapping: `AUTH_INVALID_CREDENTIALS` → 401

  **GET `/auth/me`** → `GetProfile(c *gin.Context)`
  - Extract `userID` from Gin context key set by auth middleware
  - `userService.GetProfile(userID)` → 200 with user (exclude `PasswordHash`)

  **PUT `/auth/me`** → `UpdateProfile(c *gin.Context)`
  - Bind JSON `{ name, email }`
  - `userService.UpdateProfile(userID, name, email)` → 200 with updated user

  **PUT `/auth/me/password`** → `ChangePassword(c *gin.Context)`
  - Bind JSON `{ old_password, new_password }`
  - `userService.ChangePassword(userID, old, new)` → 200 `{ message: "Password updated" }`
  - Error mapping: `AUTH_INVALID_CREDENTIALS` → 401, `VALIDATION_ERROR` → 400

- **Depends on:** P3-002, P5-002, P1-004

---

### P6-002 — Implement ProductHandler (Products, Categories, Search endpoints)

- **File:** `sneakfeet/internal/adapters/http/handler/product_handler.go`
- **Implement:** `ProductHandler` struct with field `productService ports.ProductService`
  - Constructor: `NewProductHandler(productService) *ProductHandler`

  **GET `/products`** → `ListProducts(c *gin.Context)`
  - Parse query params: `category`, `color`, `size`, `minPrice` (float), `maxPrice` (float), `search`, `page` (int, default 1), `limit` (int, default 12)
  - Build `ports.ProductFilter`; `productService.ListProducts(filter)` → paginated response (200)

  **GET `/products/featured`** → `GetFeatured(c *gin.Context)`
  - `productService.GetFeatured()` → 200 list

  **GET `/products/:id`** → `GetProduct(c *gin.Context)`
  - `productService.GetByID(c.Param("id"))` → 200 with product; `PRODUCT_NOT_FOUND` → 404

  **GET `/products/:id/variants`** → `GetVariants(c *gin.Context)`
  - `productService.GetVariants(c.Param("id"))` → 200 list; `PRODUCT_NOT_FOUND` → 404

  **GET `/categories`** → `ListCategories(c *gin.Context)`
  - `productService.GetCategories()` → 200 list

  **GET `/categories/:slug/products`** → `GetProductsByCategory(c *gin.Context)`
  - `productService.GetProductsByCategory(c.Param("slug"))` → 200 list; not found → 404

  **GET `/search`** → `Search(c *gin.Context)`
  - Parse same query params as `ListProducts`; additionally map `q` param to `filter.Search`
  - Delegate to `productService.ListProducts(filter)` → paginated response (200)

- **Depends on:** P3-002, P5-003, P1-004

---

### P6-003 — Implement CartHandler

- **File:** `sneakfeet/internal/adapters/http/handler/cart_handler.go`
- **Implement:** `CartHandler` struct with field `cartService ports.CartService`
  - Constructor: `NewCartHandler(cartService) *CartHandler`

  **GET `/cart`** → `GetCart(c *gin.Context)`
  - `cartService.GetCart(userID)` → 200 `{ cart, items }`

  **POST `/cart/items`** → `AddItem(c *gin.Context)`
  - Bind JSON `{ variant_id, quantity }`; validate `quantity >= 1` → 400 `VALIDATION_ERROR`
  - `cartService.AddItem(userID, variantID, quantity)` → 201 with CartItem
  - Error mapping: `VARIANT_NOT_FOUND` → 404, `VARIANT_OUT_OF_STOCK` → 400

  **PUT `/cart/items/:itemId`** → `UpdateItem(c *gin.Context)`
  - Bind JSON `{ quantity }`
  - `cartService.UpdateItem(userID, c.Param("itemId"), quantity)` → 200 with updated CartItem
  - Error mapping: `CART_ITEM_NOT_FOUND` → 404

  **DELETE `/cart/items/:itemId`** → `RemoveItem(c *gin.Context)`
  - `cartService.RemoveItem(userID, c.Param("itemId"))` → 200 `{ message: "Item removed" }`
  - Error mapping: `CART_ITEM_NOT_FOUND` → 404

  **DELETE `/cart`** → `ClearCart(c *gin.Context)`
  - `cartService.ClearCart(userID)` → 200 `{ message: "Cart cleared" }`

- **Depends on:** P3-002, P5-004, P1-004

---

### P6-004 — Implement WishlistHandler

- **File:** `sneakfeet/internal/adapters/http/handler/wishlist_handler.go`
- **Implement:** `WishlistHandler` struct with field `wishlistService ports.WishlistService`
  - Constructor: `NewWishlistHandler(wishlistService) *WishlistHandler`

  **GET `/wishlist`** → `GetWishlist(c *gin.Context)`
  - `wishlistService.GetWishlist(userID)` → 200 `{ wishlist, items }`

  **POST `/wishlist/items`** → `AddItem(c *gin.Context)`
  - Bind JSON `{ product_id }`
  - `wishlistService.AddItem(userID, productID)` → 201 with WishlistItem
  - Error mapping: `PRODUCT_NOT_FOUND` → 404

  **DELETE `/wishlist/items/:itemId`** → `RemoveItem(c *gin.Context)`
  - `wishlistService.RemoveItem(userID, c.Param("itemId"))` → 200 `{ message: "Item removed" }`
  - Error mapping: not found → 404, not owner → 403

- **Depends on:** P3-002, P5-005, P1-004

---

### P6-005 — Implement OrderHandler

- **File:** `sneakfeet/internal/adapters/http/handler/order_handler.go`
- **Implement:** `OrderHandler` struct with field `orderService ports.OrderService`
  - Constructor: `NewOrderHandler(orderService) *OrderHandler`

  **GET `/orders`** → `ListOrders(c *gin.Context)`
  - `orderService.ListOrders(userID)` → 200 list

  **GET `/orders/:id`** → `GetOrder(c *gin.Context)`
  - `orderService.GetOrder(userID, c.Param("id"))` → 200 `{ order, items }`
  - Error mapping: `ORDER_NOT_FOUND` → 404, not owner → 403

  **POST `/orders`** → `Checkout(c *gin.Context)`
  - `orderService.Checkout(userID)` → 201 with order
  - Error mapping: `VARIANT_OUT_OF_STOCK` → 400, empty cart → 400, `VARIANT_NOT_FOUND` → 404

  **POST `/orders/:id/pay`** → `Pay(c *gin.Context)`
  - `orderService.Pay(userID, c.Param("id"))` → 200 with updated order
  - Error mapping: `ORDER_ALREADY_PAID` → 409, `ORDER_NOT_FOUND` → 404

  **PUT `/orders/:id/cancel`** → `CancelOrder(c *gin.Context)`
  - `orderService.CancelOrder(userID, c.Param("id"))` → 200 with updated order
  - Error mapping: `ORDER_CANNOT_CANCEL` → 403, `ORDER_NOT_FOUND` → 404

- **Depends on:** P3-002, P5-006, P1-004

---

### P6-006 — Implement ReviewHandler

- **File:** `sneakfeet/internal/adapters/http/handler/review_handler.go`
- **Implement:** `ReviewHandler` struct with field `reviewService ports.ReviewService`
  - Constructor: `NewReviewHandler(reviewService) *ReviewHandler`

  **GET `/products/:id/reviews`** → `GetReviews(c *gin.Context)`
  - `reviewService.GetReviews(c.Param("id"))` → 200 list (empty slice if none)

  **POST `/products/:id/reviews`** → `SubmitReview(c *gin.Context)` _(JWT required)_
  - Bind JSON `{ order_id, rating, comment }`
  - `reviewService.SubmitReview(userID, productID, orderID, rating, comment)` → 201 with review
  - Error mapping: `REVIEW_ALREADY_SUBMITTED` → 409, `REVIEW_NO_DELIVERED_ORDER` → 403, `VALIDATION_ERROR` → 400

  **DELETE `/reviews/:id`** → `DeleteReview(c *gin.Context)` _(JWT required)_
  - `reviewService.DeleteReview(userID, c.Param("id"))` → 200 `{ message: "Review deleted" }`
  - Error mapping: not found → 404, not owner → 403

- **Depends on:** P3-002, P5-007, P1-004

---

## Phase 7 — Middleware

> Goal: Implement JWT auth middleware and an error-to-HTTP mapping helper so handler error handling is DRY.

---

### P7-001 — Implement JWT auth middleware

- **File:** `sneakfeet/internal/adapters/http/middleware/auth.go`
- **Implement:** `AuthMiddleware(jwtSecret string) gin.HandlerFunc`
  1. Read `Authorization` header; split on space; expect format `Bearer <token>`
  2. If header missing or format wrong → respond 401 `AUTH_UNAUTHORIZED` + `c.Abort()`; return
  3. Call `pkgjwt.ParseToken(token, jwtSecret)` → if error → respond 401 `AUTH_UNAUTHORIZED` + `c.Abort()`; return
  4. `c.Set("userID", claims.UserID)`
  5. `c.Set("email", claims.Email)`
  6. `c.Next()`
- **Depends on:** P5-001, P1-004

---

### P7-002 — Implement AppError type and error mapping helper

- **File:** `sneakfeet/internal/adapters/http/middleware/errors.go`
- **Implement:**
  - `AppError` struct: `Code string`, `Message string`, `HTTPStatus int`; implements `error` interface via `Error() string`
  - `NewAppError(code, message string, httpStatus int) *AppError` constructor
  - `HandleServiceError(c *gin.Context, err error)` function:
    - Type-assert to `*AppError`; if match → `c.JSON(httpStatus, response.ErrorResponse(code, message))`
    - If not `AppError`: `c.JSON(500, response.ErrorResponse("INTERNAL_ERROR", err.Error()))`
    - Call `c.Abort()` in both cases
  - Pre-built `AppError` factories for every error code (to be used by service layer):
    - `ErrAuthInvalidCredentials()`, `ErrAuthEmailTaken()`, `ErrAuthUnauthorized()`
    - `ErrProductNotFound()`, `ErrVariantOutOfStock()`, `ErrVariantNotFound()`
    - `ErrCartItemNotFound()`
    - `ErrOrderNotFound()`, `ErrOrderCannotCancel()`, `ErrOrderAlreadyPaid()`
    - `ErrReviewAlreadySubmitted()`, `ErrReviewNoDeliveredOrder()`
    - `ErrValidation(message string)`
- **Depends on:** P1-004

---

## Phase 8 — Router

> Goal: Register all 28 API endpoints under `/api/v1`, group by auth requirement, and wire handler instances.

---

### P8-001 — Implement Gin router wiring

- **File:** `sneakfeet/internal/adapters/http/router.go`
- **Implement:** `NewRouter(userH *handler.UserHandler, productH *handler.ProductHandler, cartH *handler.CartHandler, wishlistH *handler.WishlistHandler, orderH *handler.OrderHandler, reviewH *handler.ReviewHandler, jwtSecret string) *gin.Engine`

  1. `r := gin.Default()` (logger + recovery middleware included)
  2. `api := r.Group("/api/v1")`
  3. **Public group** `pub := api.Group("")` — no extra middleware:

     | Method | Path | Handler |
     |--------|------|---------|
     | POST | `/auth/register` | `userH.Register` |
     | POST | `/auth/login` | `userH.Login` |
     | GET | `/products` | `productH.ListProducts` |
     | GET | `/products/featured` | `productH.GetFeatured` |
     | GET | `/products/:id` | `productH.GetProduct` |
     | GET | `/products/:id/variants` | `productH.GetVariants` |
     | GET | `/products/:id/reviews` | `reviewH.GetReviews` |
     | GET | `/categories` | `productH.ListCategories` |
     | GET | `/categories/:slug/products` | `productH.GetProductsByCategory` |
     | GET | `/search` | `productH.Search` |

  4. **Protected group** `auth := api.Group("").Use(middleware.AuthMiddleware(jwtSecret))`:

     | Method | Path | Handler |
     |--------|------|---------|
     | GET | `/auth/me` | `userH.GetProfile` |
     | PUT | `/auth/me` | `userH.UpdateProfile` |
     | PUT | `/auth/me/password` | `userH.ChangePassword` |
     | GET | `/cart` | `cartH.GetCart` |
     | POST | `/cart/items` | `cartH.AddItem` |
     | PUT | `/cart/items/:itemId` | `cartH.UpdateItem` |
     | DELETE | `/cart/items/:itemId` | `cartH.RemoveItem` |
     | DELETE | `/cart` | `cartH.ClearCart` |
     | GET | `/wishlist` | `wishlistH.GetWishlist` |
     | POST | `/wishlist/items` | `wishlistH.AddItem` |
     | DELETE | `/wishlist/items/:itemId` | `wishlistH.RemoveItem` |
     | GET | `/orders` | `orderH.ListOrders` |
     | GET | `/orders/:id` | `orderH.GetOrder` |
     | POST | `/orders` | `orderH.Checkout` |
     | POST | `/orders/:id/pay` | `orderH.Pay` |
     | PUT | `/orders/:id/cancel` | `orderH.CancelOrder` |
     | POST | `/products/:id/reviews` | `reviewH.SubmitReview` |
     | DELETE | `/reviews/:id` | `reviewH.DeleteReview` |

  5. Total routes: **28** (10 public + 18 protected)
  6. Return `r`

- **Depends on:** P6-001, P6-002, P6-003, P6-004, P6-005, P6-006, P7-001

---

## Phase 9 — Seeder

> Goal: Populate the in-memory store with realistic startup data so the app works immediately after launch.

---

### P9-001 — Implement startup seeder

- **File:** `sneakfeet/seed/seed.go`
- **Implement:** `Seed(s *store.MemoryStore, bcryptCost int) error`

  **Step 1 — Categories (4):**
  | Name | Slug |
  |------|------|
  | Running | running |
  | Casual | casual |
  | Sport | sport |
  | Limited Edition | limited-edition |
  Each with a new `uuid.NewString()` ID; write to `s.Categories`.

  **Step 2 — Products (10):**
  - 4 Running, 2 Casual, 2 Sport, 2 Limited Edition
  - 3 marked `IsFeatured = true` (spread across categories)
  - All with `Brand = "SneakFeet"`
  - Prices ranging from 850000 to 2500000
  - 2–3 placeholder image URLs each (e.g., `"https://placehold.co/600x400?text=ProductName"`)
  - Write to `s.Products`

  **Step 3 — ProductVariants (80):**
  - For each product: 4 sizes (`"40"`, `"41"`, `"42"`, `"43"`) × 2 colors (`"Black"`, `"White"`) = 8 variants
  - SKU format: `fmt.Sprintf("SNKFT-%02d-%s-%s", productIndex, size, colorAbbrev)` where `colorAbbrev` is `"BLK"` or `"WHT"`
  - `Stock = 10` for each variant
  - Write to `s.Variants`

  **Step 4 — Demo User (1):**
  - Email: `demo@sneakfeet.com`, Password: `password123` (bcrypt hashed at cost = `bcryptCost`)
  - Role: `"customer"`, Name: `"Demo User"`
  - Write to `s.Users`
  - Create empty Cart: `s.Carts[cartID] = &domain.Cart{ID: uuid, UserID: demoUser.ID}`
  - Create empty Wishlist: `s.Wishlists[wishlistID] = &domain.Wishlist{ID: uuid, UserID: demoUser.ID}`

- **Depends on:** P2-008

---

## Phase 10 — Main Entry Point

> Goal: Wire all concrete implementations together and start the HTTP server. This is the only file that imports both application and adapter packages.

---

### P10-001 — Implement main.go

- **File:** `sneakfeet/cmd/main.go`
- **Implement:**

  **1. Read environment variables (with defaults):**
  ```go
  jwtSecret := getEnvOrDefault("JWT_SECRET", "sneakfeet-secret-key")
  port      := getEnvOrDefault("PORT", "8080")
  ```
  Helper: `func getEnvOrDefault(key, fallback string) string`

  **2. Create shared store:**
  ```go
  s := store.NewMemoryStore()
  ```

  **3. Instantiate repositories:**
  ```go
  userRepo     := repository.NewUserRepository(s)
  productRepo  := repository.NewProductRepository(s)
  variantRepo  := repository.NewVariantRepository(s)
  categoryRepo := repository.NewCategoryRepository(s)
  cartRepo     := repository.NewCartRepository(s)
  wishlistRepo := repository.NewWishlistRepository(s)
  orderRepo    := repository.NewOrderRepository(s)
  reviewRepo   := repository.NewReviewRepository(s)
  ```

  **4. Run seeder (must run before services start):**
  ```go
  if err := seed.Seed(s, bcrypt.DefaultCost); err != nil {
      log.Fatalf("seed failed: %v", err)
  }
  ```

  **5. Instantiate services:**
  ```go
  userSvc     := application.NewUserService(userRepo, cartRepo, wishlistRepo, jwtSecret)
  productSvc  := application.NewProductService(productRepo, variantRepo, categoryRepo)
  cartSvc     := application.NewCartService(cartRepo, variantRepo)
  wishlistSvc := application.NewWishlistService(wishlistRepo, productRepo)
  orderSvc    := application.NewOrderService(orderRepo, cartRepo, variantRepo, productRepo)
  reviewSvc   := application.NewReviewService(reviewRepo, orderRepo, variantRepo)
  ```

  **6. Instantiate handlers:**
  ```go
  userH     := handler.NewUserHandler(userSvc)
  productH  := handler.NewProductHandler(productSvc)
  cartH     := handler.NewCartHandler(cartSvc)
  wishlistH := handler.NewWishlistHandler(wishlistSvc)
  orderH    := handler.NewOrderHandler(orderSvc)
  reviewH   := handler.NewReviewHandler(reviewSvc)
  ```

  **7. Wire router:**
  ```go
  r := httpAdapter.NewRouter(userH, productH, cartH, wishlistH, orderH, reviewH, jwtSecret)
  ```

  **8. Start server:**
  ```go
  log.Printf("SneakFeet API listening on :%s", port)
  if err := r.Run(":" + port); err != nil {
      log.Fatalf("server error: %v", err)
  }
  ```

- **Depends on:** P8-001, P9-001

---

## Phase 11 — Build Verification

> Goal: Confirm the project compiles with zero errors and zero warnings.

---

### P11-001 — Verify build passes

- **File:** _(no new file; commands run in `sneakfeet/` directory)_
- **Steps:**
  1. `go mod tidy` — sync `go.sum`, remove unused modules
  2. `go build ./...` — must exit code 0 with no error output
  3. `go vet ./...` — must produce zero warnings
  4. If any error: trace back to the failing file, fix it, re-run from step 1
  5. Mark complete only when all three commands pass cleanly
- **Depends on:** P10-001

---

## Endpoint Coverage Checklist

| # | Method | Path | Public/Protected | Phase | Task |
|---|--------|------|-----------------|-------|------|
| 1 | POST | `/api/v1/auth/register` | Public | P6 | P6-001 |
| 2 | POST | `/api/v1/auth/login` | Public | P6 | P6-001 |
| 3 | GET | `/api/v1/auth/me` | Protected | P6 | P6-001 |
| 4 | PUT | `/api/v1/auth/me` | Protected | P6 | P6-001 |
| 5 | PUT | `/api/v1/auth/me/password` | Protected | P6 | P6-001 |
| 6 | GET | `/api/v1/products` | Public | P6 | P6-002 |
| 7 | GET | `/api/v1/products/featured` | Public | P6 | P6-002 |
| 8 | GET | `/api/v1/products/:id` | Public | P6 | P6-002 |
| 9 | GET | `/api/v1/products/:id/variants` | Public | P6 | P6-002 |
| 10 | GET | `/api/v1/categories` | Public | P6 | P6-002 |
| 11 | GET | `/api/v1/categories/:slug/products` | Public | P6 | P6-002 |
| 12 | GET | `/api/v1/cart` | Protected | P6 | P6-003 |
| 13 | POST | `/api/v1/cart/items` | Protected | P6 | P6-003 |
| 14 | PUT | `/api/v1/cart/items/:itemId` | Protected | P6 | P6-003 |
| 15 | DELETE | `/api/v1/cart/items/:itemId` | Protected | P6 | P6-003 |
| 16 | DELETE | `/api/v1/cart` | Protected | P6 | P6-003 |
| 17 | GET | `/api/v1/wishlist` | Protected | P6 | P6-004 |
| 18 | POST | `/api/v1/wishlist/items` | Protected | P6 | P6-004 |
| 19 | DELETE | `/api/v1/wishlist/items/:itemId` | Protected | P6 | P6-004 |
| 20 | GET | `/api/v1/orders` | Protected | P6 | P6-005 |
| 21 | GET | `/api/v1/orders/:id` | Protected | P6 | P6-005 |
| 22 | POST | `/api/v1/orders` | Protected | P6 | P6-005 |
| 23 | POST | `/api/v1/orders/:id/pay` | Protected | P6 | P6-005 |
| 24 | PUT | `/api/v1/orders/:id/cancel` | Protected | P6 | P6-005 |
| 25 | GET | `/api/v1/products/:id/reviews` | Public | P6 | P6-006 |
| 26 | POST | `/api/v1/products/:id/reviews` | Protected | P6 | P6-006 |
| 27 | DELETE | `/api/v1/reviews/:id` | Protected | P6 | P6-006 |
| 28 | GET | `/api/v1/search` | Public | P6 | P6-002 |

---

## Business Rules Enforcement Checklist

| Rule | Enforced In |
|------|-------------|
| Password minimum 8 characters | P5-002 `Register`, P5-002 `ChangePassword` |
| Email uniqueness on registration | P5-002 `Register` → `AUTH_EMAIL_TAKEN` / 409 |
| Email uniqueness on profile update | P5-002 `UpdateProfile` → `AUTH_EMAIL_TAKEN` / 409 |
| JWT HS256, 24h expiry | P5-001 `GenerateToken` |
| Password stored as bcrypt hash, never plaintext | P5-002 `Register`, `ChangePassword` |
| Cart auto-created on registration | P5-002 `Register` (step 6) |
| Wishlist auto-created on registration | P5-002 `Register` (step 7) |
| One review per user per product | P5-007 `SubmitReview` → `REVIEW_ALREADY_SUBMITTED` / 409 |
| Review requires a delivered order containing the product | P5-007 `SubmitReview` → `REVIEW_NO_DELIVERED_ORDER` / 403 |
| Review rating must be 1–5 | P5-007 `SubmitReview` → `VALIDATION_ERROR` / 400 |
| Cancel only pending or paid orders | P5-006 `CancelOrder` → `ORDER_CANNOT_CANCEL` / 403 |
| Pay only pending orders | P5-006 `Pay` → `ORDER_ALREADY_PAID` / 409 |
| Stock deducted at checkout | P5-006 `Checkout` → `UpdateStock(-quantity)` per item |
| Stock restored on cancellation | P5-006 `CancelOrder` → `UpdateStock(+quantity)` per item |
| Stock pre-validated before checkout | P5-006 `Checkout` (step 3) → `VARIANT_OUT_OF_STOCK` / 400 |
| Stock validated before adding to cart | P5-004 `AddItem` (step 2) → `VARIANT_OUT_OF_STOCK` / 400 |
| Price snapshot stored on OrderItem | P5-006 `Checkout` → `OrderItem.Price = product.Price` |
| Cart is cleared after checkout | P5-006 `Checkout` (step 8) → `ClearCart` |
| User can only access own cart/orders/wishlist | P5-004, P5-005, P5-006 ownership validation |

---

## Dependency Graph

```
P1-001 → P1-002 → P1-003 → P1-004
                         ↓
P2-001..P2-007 ─────────────────────→ P2-008
                                         ↓
P3-001 (depends on P2-001..P2-007) ──→ P3-002
                                         ↓
P4-001..P4-006 (depend on P2-008, P3-001)
                                         ↓
P5-001 (jwt, depends on P1-003)
P5-002..P5-007 (depend on P3-002, P4-*)
                                         ↓
P6-001..P6-006 (depend on P3-002, P5-*, P1-004)
                                         ↓
P7-001 (depends on P5-001, P1-004)
P7-002 (depends on P1-004)
                                         ↓
P8-001 (depends on P6-*, P7-001)
P9-001 (depends on P2-008)
                                         ↓
P10-001 (depends on P8-001, P9-001)
                                         ↓
P11-001 (depends on P10-001)
```

All phases are strictly ordered. No phase may begin until all tasks in its predecessor phase are complete.
