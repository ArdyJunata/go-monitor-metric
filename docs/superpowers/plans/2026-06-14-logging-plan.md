# Implementation Plan: Logging Feature

This plan breaks down the Logging Feature Design Spec (`2026-06-14-logging-design.md`) into ordered, atomic tasks following the required phases.

## Summary

| Phase | Name | Total Tasks |
|-------|------|-------------|
| 1 | Project Initialization | 1 |
| 2 | Domain Layer | 0 |
| 3 | Ports / Interfaces | 2 |
| 4 | In-Memory Repositories | 8 |
| 5 | Application Services | 7 |
| 6 | HTTP Handlers | 7 |
| 7 | Middleware | 1 |
| 8 | Router | 1 |
| 9 | Seeder | 0 |
| 10 | Main Entry Point | 1 |
| 11 | Build Verification | 1 |

---

## Phase 1: Project Initialization

### P1-001 — Create logger utility package
- **File:** `backend/pkg/logger/logger.go`
- **Implement:** Create a utility package. Implement `FromContext(ctx context.Context) *slog.Logger` that extracts `trace_id` from the context (if it exists) and returns a `slog.Logger` instance augmented with `slog.String("trace_id", traceID)`.
- **Depends on:** None

---

## Phase 2: Domain Layer

*(No domain layer changes required for the logging feature.)*

---

## Phase 3: Ports / Interfaces

### P3-001 — Refactor Repository Interfaces
- **File:** `backend/internal/ports/repository.go`
- **Implement:** Add `ctx context.Context` as the first parameter to all methods in all repository interfaces.
- **Depends on:** None

### P3-002 — Refactor Service Interfaces
- **File:** `backend/internal/ports/service.go`
- **Implement:** Add `ctx context.Context` as the first parameter to all methods in all service interfaces.
- **Depends on:** None

---

## Phase 4: In-Memory Repositories

### P4-001 — Update Cart Repository
- **File:** `backend/internal/adapters/repository/cart_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter to satisfy the updated `CartRepository` interface.
- **Depends on:** P3-001

### P4-002 — Update Category Repository
- **File:** `backend/internal/adapters/repository/category_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter.
- **Depends on:** P3-001

### P4-003 — Update Order Repository
- **File:** `backend/internal/adapters/repository/order_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter.
- **Depends on:** P3-001

### P4-004 — Update Product Repository
- **File:** `backend/internal/adapters/repository/product_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter.
- **Depends on:** P3-001

### P4-005 — Update Review Repository
- **File:** `backend/internal/adapters/repository/review_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter.
- **Depends on:** P3-001

### P4-006 — Update User Repository
- **File:** `backend/internal/adapters/repository/user_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter.
- **Depends on:** P3-001

### P4-007 — Update Wishlist Repository
- **File:** `backend/internal/adapters/repository/wishlist_repo.go`
- **Implement:** Update all method signatures and implementations to accept `ctx context.Context` as the first parameter.
- **Depends on:** P3-001

### P4-008 — Fix Repository Tests
- **File:** `backend/internal/adapters/repository/repo_test.go`
- **Implement:** Pass `context.Background()` or a mock context to all repository method calls in the tests to fix compilation errors.
- **Depends on:** P4-001 to P4-007

---

## Phase 5: Application Services

### P5-001 — Update Cart Service
- **File:** `backend/internal/application/cart_service.go`
- **Implement:** Update all methods to accept `ctx context.Context` as the first parameter. Pass `ctx` to the underlying repository calls. Utilize `logger.FromContext(ctx)` to log operations at `info` or `debug` level within each usecase method.
- **Depends on:** P1-001, P3-002, P4-001

### P5-002 — Update Order Service
- **File:** `backend/internal/application/order_service.go`
- **Implement:** Update methods to accept `ctx`, pass it to repos, and log operations using `logger.FromContext(ctx)`.
- **Depends on:** P1-001, P3-002, P4-003

### P5-003 — Update Product Service
- **File:** `backend/internal/application/product_service.go`
- **Implement:** Update methods to accept `ctx`, pass it to repos, and log operations using `logger.FromContext(ctx)`.
- **Depends on:** P1-001, P3-002, P4-004

### P5-004 — Update Review Service
- **File:** `backend/internal/application/review_service.go`
- **Implement:** Update methods to accept `ctx`, pass it to repos, and log operations using `logger.FromContext(ctx)`.
- **Depends on:** P1-001, P3-002, P4-005

### P5-005 — Update User Service
- **File:** `backend/internal/application/user_service.go`
- **Implement:** Update methods to accept `ctx`, pass it to repos, and log operations using `logger.FromContext(ctx)`.
- **Depends on:** P1-001, P3-002, P4-006

### P5-006 — Update Wishlist Service
- **File:** `backend/internal/application/wishlist_service.go`
- **Implement:** Update methods to accept `ctx`, pass it to repos, and log operations using `logger.FromContext(ctx)`.
- **Depends on:** P1-001, P3-002, P4-007

### P5-007 — Fix Service Tests
- **File:** `backend/internal/application/service_test.go`
- **Implement:** Pass `context.Background()` or a mock context to all service method calls in the tests to fix compilation errors.
- **Depends on:** P5-001 to P5-006

---

## Phase 6: HTTP Handlers

### P6-001 — Update Cart Handler
- **File:** `backend/internal/adapters/http/handler/cart_handler.go`
- **Implement:** Update handler methods to extract context via `c.Request.Context()` and pass it as the first argument to the service method calls.
- **Depends on:** P5-001

### P6-002 — Update Order Handler
- **File:** `backend/internal/adapters/http/handler/order_handler.go`
- **Implement:** Pass `c.Request.Context()` to service method calls.
- **Depends on:** P5-002

### P6-003 — Update Product Handler
- **File:** `backend/internal/adapters/http/handler/product_handler.go`
- **Implement:** Pass `c.Request.Context()` to service method calls.
- **Depends on:** P5-003

### P6-004 — Update Review Handler
- **File:** `backend/internal/adapters/http/handler/review_handler.go`
- **Implement:** Pass `c.Request.Context()` to service method calls.
- **Depends on:** P5-004

### P6-005 — Update User Handler
- **File:** `backend/internal/adapters/http/handler/user_handler.go`
- **Implement:** Pass `c.Request.Context()` to service method calls.
- **Depends on:** P5-005

### P6-006 — Update Wishlist Handler
- **File:** `backend/internal/adapters/http/handler/wishlist_handler.go`
- **Implement:** Pass `c.Request.Context()` to service method calls.
- **Depends on:** P5-006

### P6-007 — Fix Handler Tests
- **File:** `backend/internal/adapters/http/handler/handler_test.go`
- **Implement:** Update any tests testing the handlers to account for context changes if mock services are used.
- **Depends on:** P6-001 to P6-006

---

## Phase 7: Middleware

### P7-001 — Create Logging Middleware
- **File:** `backend/internal/adapters/http/middleware/logger.go`
- **Implement:** Create a Gin middleware that:
  1. Checks for `X-Trace-Id` header; generates a new UUID if absent.
  2. Attaches `trace_id` to `gin.Context` and to `c.Request` using `c.Request.WithContext(...)`.
  3. Logs "Incoming Request" with timestamp, method, path, host, headers, body, and trace_id. (Use `io.NopCloser(bytes.NewBuffer(bodyBytes))` to restore body).
  4. Wraps `gin.ResponseWriter` to capture status code and response body.
  5. Calls `c.Next()`.
  6. Logs "Finish Request" with all incoming fields + status code and duration (`time.Since`).
- **Depends on:** P1-001

---

## Phase 8: Router

### P8-001 — Register Logging Middleware
- **File:** `backend/internal/adapters/http/router.go`
- **Implement:** Register the new logging middleware to the Gin engine (e.g., `router.Use(middleware.Logger())`) so it intercepts all incoming HTTP requests.
- **Depends on:** P7-001

---

## Phase 9: Seeder

*(No seeder changes required for the logging feature.)*

---

## Phase 10: Main Entry Point

### P10-001 — Setup Logger Configuration
- **File:** `backend/cmd/main.go`
- **Implement:** Read `LOG_LEVEL` and `LOG_ENABLED` from environment variables. Initialize the global `slog.Logger` with `slog.NewJSONHandler` outputting to `os.Stdout`. Apply the configured log level.
- **Depends on:** None

---

## Phase 11: Build Verification

### P11-001 — Verify Build and Tests
- **File:** `backend/`
- **Implement:** Run `go build ./...` and `go test ./...` in the backend directory to ensure the project compiles and all tests pass. Fix any compilation or minor testing issues related to the newly introduced context passing.
- **Depends on:** All previous tasks
