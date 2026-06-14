# SneakFeet Backend — Design Specification

**Date:** 2026-06-14
**Author:** ArdyJunata
**Status:** Approved
**Scope:** Backend only (Go Gin + In-Memory Database)

---

## 1. Overview

SneakFeet is a shoe brand store backend built with Go Gin and an in-memory database. This document covers the full backend design for the SneakFeet shopping platform including domain models, API endpoints, authentication, and error handling conventions.

The frontend (web UI inspired by Onitsuka Tiger) will be built separately. This backend exposes a RESTful JSON API consumed by the frontend.

---

## 2. Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go |
| Web Framework | Gin |
| Database | In-Memory (maps + sync.RWMutex) |
| Authentication | JWT (HS256, 24h expiry) |
| Password Hashing | bcrypt |
| ID Generation | UUID v4 |

---

## 3. Architecture

**Pattern:** Clean / Hexagonal Architecture

The system is divided into 4 layers:

1. **Domain** — Core business entities and interfaces. Zero external dependencies.
2. **Ports** — Go interfaces (contracts) for repositories and services.
3. **Application** — Use cases and business logic. Depends only on ports.
4. **Adapters** — Concrete implementations: in-memory repositories and Gin HTTP handlers.

### Project Structure

```
sneakfeet/
├── cmd/
│   └── main.go                        # Entry point, dependency wiring
├── internal/
│   ├── domain/                        # Core entities (no dependencies)
│   │   ├── user.go
│   │   ├── product.go
│   │   ├── order.go
│   │   ├── cart.go
│   │   ├── wishlist.go
│   │   └── review.go
│   ├── ports/                         # Interfaces / contracts
│   │   ├── repository.go
│   │   └── service.go
│   ├── application/                   # Business logic / use cases
│   │   ├── user_service.go
│   │   ├── product_service.go
│   │   ├── order_service.go
│   │   ├── cart_service.go
│   │   ├── wishlist_service.go
│   │   └── review_service.go
│   ├── adapters/
│   │   ├── repository/                # In-memory implementations
│   │   │   ├── user_repo.go
│   │   │   ├── product_repo.go
│   │   │   ├── order_repo.go
│   │   │   ├── cart_repo.go
│   │   │   ├── wishlist_repo.go
│   │   │   └── review_repo.go
│   │   └── http/                      # Gin HTTP adapter
│   │       ├── router.go
│   │       ├── middleware/
│   │       │   └── auth.go            # JWT middleware
│   │       └── handler/
│   │           ├── user_handler.go
│   │           ├── product_handler.go
│   │           ├── order_handler.go
│   │           ├── cart_handler.go
│   │           ├── wishlist_handler.go
│   │           └── review_handler.go
│   └── infrastructure/
│       └── store/
│           └── memory_store.go        # Shared in-memory store
├── pkg/
│   └── jwt/                           # JWT helpers
├── seed/
│   └── seed.go                        # Startup data seeder
├── go.mod
└── go.sum
```

---

## 4. Data Models

### User
```go
User {
    ID           string    // UUID v4
    Name         string
    Email        string    // unique
    PasswordHash string    // bcrypt
    Role         string    // "customer"
    CreatedAt    time.Time
}
```

### Product
```go
Product {
    ID          string
    Name        string
    Description string
    Brand       string    // "SneakFeet"
    Category    string    // matches Category.Name
    Price       float64
    Images      []string  // image URLs
    IsFeatured  bool      // shown in hero section
    CreatedAt   time.Time
}
```

### ProductVariant
```go
ProductVariant {
    ID        string
    ProductID string
    Size      string  // "38" | "39" | "40" | "41" | "42" | "43" | "44"
    Color     string  // e.g. "Black" | "White" | "Red"
    Stock     int
    SKU       string  // e.g. "SNKFT-001-42-BLK"
}
```

### Category
```go
Category {
    ID   string
    Name string  // "Running" | "Casual" | "Sport" | "Limited Edition"
    Slug string  // "running" | "casual" | "sport" | "limited-edition"
}
```

### Cart & CartItem
```go
Cart {
    ID     string
    UserID string  // one cart per user
}

CartItem {
    ID        string
    CartID    string
    VariantID string  // ProductVariant.ID
    Quantity  int
}
```

### Wishlist & WishlistItem
```go
Wishlist {
    ID     string
    UserID string
}

WishlistItem {
    ID         string
    WishlistID string
    ProductID  string  // tracks product, not specific variant
}
```

### Order & OrderItem
```go
Order {
    ID         string
    UserID     string
    Status     string    // "pending" | "paid" | "shipped" | "delivered" | "cancelled"
    TotalPrice float64
    CreatedAt  time.Time
    UpdatedAt  time.Time
}

OrderItem {
    ID        string
    OrderID   string
    VariantID string
    Quantity  int
    Price     float64   // price snapshot at time of order
}
```

### Review
```go
Review {
    ID        string
    UserID    string
    ProductID string
    OrderID   string    // must reference a delivered order
    Rating    int       // 1–5 stars
    CreatedAt time.Time
}
```

### Entity Relationships
```
User ──────── Cart ──────── CartItem ──── ProductVariant ──── Product
         └─── Wishlist ──── WishlistItem ─────────────────── Product
         └─── Order ─────── OrderItem ──── ProductVariant
         └─── Review ──────────────────────────────────────── Product
Product ─────────────────── Category
```

---

## 5. Authentication

### JWT Configuration
| Property | Value |
|----------|-------|
| Algorithm | HS256 |
| Expiry | 24 hours |
| Header | `Authorization: Bearer <token>` |

### JWT Payload
```json
{
  "user_id": "uuid",
  "email":   "user@example.com",
  "role":    "customer",
  "exp":     1234567890
}
```

### Registration Flow
1. Validate input (name, email, password)
2. Check email uniqueness → `409` if taken
3. Hash password with bcrypt
4. Create User in memory store
5. Auto-create empty Cart & Wishlist for user
6. Return user profile (login separately for token)

### Login Flow
1. Find user by email
2. Compare password hash with bcrypt
3. Generate JWT token
4. Return `{ token, user }`

### Middleware
- Extract Bearer token from `Authorization` header
- Validate signature and expiry
- Inject `userID` into Gin context
- Return `401` if missing or invalid

---

## 6. API Endpoints

Base URL: `/api/v1`
Legend: 🔓 Public | 🔐 JWT Required

### Auth
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/auth/register` | 🔓 | Register new account |
| POST | `/auth/login` | 🔓 | Login, returns JWT |
| GET | `/auth/me` | 🔐 | Get own profile |
| PUT | `/auth/me` | 🔐 | Update name/email |
| PUT | `/auth/me/password` | 🔐 | Change password |

### Products
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/products` | 🔓 | List products (filter: category, color, size, price range, search) |
| GET | `/products/featured` | 🔓 | Featured products for hero section |
| GET | `/products/:id` | 🔓 | Product detail + variants |
| GET | `/products/:id/variants` | 🔓 | All size/color/stock variants |

### Categories
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/categories` | 🔓 | All categories (for navbar) |
| GET | `/categories/:slug/products` | 🔓 | Products in a category |

### Cart
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/cart` | 🔐 | Get user's cart |
| POST | `/cart/items` | 🔐 | Add item (variantID + quantity) |
| PUT | `/cart/items/:itemId` | 🔐 | Update item quantity |
| DELETE | `/cart/items/:itemId` | 🔐 | Remove item |
| DELETE | `/cart` | 🔐 | Clear entire cart |

### Wishlist
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/wishlist` | 🔐 | Get user's wishlist |
| POST | `/wishlist/items` | 🔐 | Add product to wishlist |
| DELETE | `/wishlist/items/:itemId` | 🔐 | Remove from wishlist |

### Orders
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/orders` | 🔐 | List user's orders |
| GET | `/orders/:id` | 🔐 | Order detail |
| POST | `/orders` | 🔐 | Checkout (cart → order, status: pending) |
| POST | `/orders/:id/pay` | 🔐 | Simulate payment (pending → paid) |
| PUT | `/orders/:id/cancel` | 🔐 | Cancel order (only if pending or paid) |

### Reviews
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/products/:id/reviews` | 🔓 | All reviews for a product |
| POST | `/products/:id/reviews` | 🔐 | Submit star rating (requires delivered order) |
| DELETE | `/reviews/:id` | 🔐 | Delete own review |

### Search
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/search` | 🔓 | `?q=&category=&size=&color=&minPrice=&maxPrice=&page=&limit=` |

---

## 7. Business Rules

| Rule | Detail |
|------|--------|
| Password minimum length | 8 characters |
| Email uniqueness | Enforced on registration |
| JWT expiry | 24 hours |
| Password storage | bcrypt, never plain text |
| Cart & Wishlist auto-creation | Created on every new registration |
| Review uniqueness | One review per user per product |
| Review eligibility | User must have a `delivered` order containing the product |
| Order cancellation | Only allowed when status is `pending` or `paid` |
| Stock deduction | Happens at checkout (`POST /orders`) |
| Stock restoration | Happens when order is cancelled |

---

## 8. Response Format

### Success
```json
{
  "success": true,
  "data": { },
  "message": "optional"
}
```

### Error
```json
{
  "success": false,
  "error": {
    "code": "PRODUCT_NOT_FOUND",
    "message": "Product with the given ID was not found"
  }
}
```

### Paginated List
```json
{
  "success": true,
  "data": [],
  "meta": {
    "total": 50,
    "page": 1,
    "limit": 12,
    "total_pages": 5
  }
}
```

---

## 9. HTTP Status Codes

| Code | When |
|------|------|
| 200 | Successful GET, PUT |
| 201 | Successful POST (register, order, review) |
| 400 | Validation error, bad input |
| 401 | Missing or invalid JWT |
| 403 | Action not allowed (e.g. cancel a shipped order) |
| 404 | Resource not found |
| 409 | Conflict (duplicate email, already reviewed) |
| 500 | Unexpected server error |

---

## 10. Error Codes

```
AUTH_INVALID_CREDENTIALS
AUTH_EMAIL_TAKEN
AUTH_UNAUTHORIZED

PRODUCT_NOT_FOUND
VARIANT_OUT_OF_STOCK
VARIANT_NOT_FOUND

CART_ITEM_NOT_FOUND

ORDER_NOT_FOUND
ORDER_CANNOT_CANCEL
ORDER_ALREADY_PAID

REVIEW_ALREADY_SUBMITTED
REVIEW_NO_DELIVERED_ORDER

VALIDATION_ERROR
```

---

## 11. Seed Data

Seeded automatically on application startup:

| Entity | Count | Details |
|--------|-------|---------|
| Categories | 4 | Running, Casual, Sport, Limited Edition |
| Products | 10 | Mix of categories, 3 marked as featured |
| Variants | 80 | 10 products × 4 sizes × 2 colors |
| Demo user | 1 | `demo@sneakfeet.com` / `password123` |

---

## 12. Out of Scope (This Version)

- Admin panel / admin role
- Real payment gateway (Midtrans, Stripe)
- Email notifications
- Image upload (URLs are strings only)
- Frontend / UI
- Persistent database (Postgres, MySQL)
- Rate limiting
- Order shipping address
