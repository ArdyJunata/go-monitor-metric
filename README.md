# SneakFeet Backend

A shoe brand store REST API built with **Go + Gin** and an in-memory database, following **Clean/Hexagonal Architecture**.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.25+ |
| Framework | Gin |
| Database | In-Memory (maps + sync.RWMutex) |
| Auth | JWT (HS256) |
| Password | bcrypt |
| IDs | UUID v4 |

## Project Structure

```
sneakfeet/
├── cmd/main.go                        # Entry point
├── internal/
│   ├── domain/                        # Core entities
│   ├── ports/                         # Interfaces / contracts
│   ├── application/                   # Business logic
│   └── adapters/
│       ├── repository/                # In-memory implementations
│       └── http/                      # Gin handlers + middleware
├── pkg/jwt/                           # JWT helpers
├── pkg/response/                      # Response envelope helpers
└── seed/                              # Startup seed data
```

## Getting Started

```bash
cd sneakfeet
go mod tidy
go run ./cmd/main.go
```

Server starts on `http://localhost:8080`

## API Endpoints

Base URL: `/api/v1`

### Auth
| Method | Path | Auth |
|--------|------|------|
| POST | `/auth/register` | Public |
| POST | `/auth/login` | Public |
| GET | `/auth/me` | JWT |
| PUT | `/auth/me` | JWT |
| PUT | `/auth/me/password` | JWT |

### Products
| Method | Path | Auth |
|--------|------|------|
| GET | `/products` | Public |
| GET | `/products/featured` | Public |
| GET | `/products/:id` | Public |
| GET | `/products/:id/variants` | Public |

### Categories
| Method | Path | Auth |
|--------|------|------|
| GET | `/categories` | Public |
| GET | `/categories/:slug/products` | Public |

### Cart
| Method | Path | Auth |
|--------|------|------|
| GET | `/cart` | JWT |
| POST | `/cart/items` | JWT |
| PUT | `/cart/items/:itemId` | JWT |
| DELETE | `/cart/items/:itemId` | JWT |
| DELETE | `/cart` | JWT |

### Wishlist
| Method | Path | Auth |
|--------|------|------|
| GET | `/wishlist` | JWT |
| POST | `/wishlist/items` | JWT |
| DELETE | `/wishlist/items/:itemId` | JWT |

### Orders
| Method | Path | Auth |
|--------|------|------|
| GET | `/orders` | JWT |
| GET | `/orders/:id` | JWT |
| POST | `/orders` | JWT |
| POST | `/orders/:id/pay` | JWT |
| PUT | `/orders/:id/cancel` | JWT |

### Reviews
| Method | Path | Auth |
|--------|------|------|
| GET | `/products/:id/reviews` | Public |
| POST | `/products/:id/reviews` | JWT |
| DELETE | `/reviews/:id` | JWT |

### Search
| Method | Path | Auth |
|--------|------|------|
| GET | `/search?q=&category=&size=&color=&minPrice=&maxPrice=` | Public |

## Demo Credentials

```
Email:    demo@sneakfeet.com
Password: password123
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET` | `sneakfeet-secret-key` | JWT signing secret |
| `PORT` | `8080` | Server port |

## Running Tests

```bash
cd sneakfeet
go test ./...
```

79 tests covering services, repositories, and handlers.

## Project Docs

- [Design Spec](docs/superpowers/specs/2026-06-14-sneakfeet-backend-design.md)
- [Implementation Plan](docs/superpowers/plans/2026-06-14-sneakfeet-backend-plan.md)
- [Review Report](docs/superpowers/reviews/2026-06-14-sneakfeet-backend-review.md)
