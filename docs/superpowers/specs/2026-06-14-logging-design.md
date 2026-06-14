# Logging Feature Design Specification

## 1. Overview
The goal of this feature is to implement robust, centralized logging across the SneakFeet backend to monitor requests and responses. All logs will be output in JSON format using the standard `log/slog` library and will include a consistent `trace_id` linking the HTTP middleware all the way down to the usecase (service) layer.

## 2. Configuration
*   **Environment Variables**: Introduce `LOG_LEVEL` (debug, info, warn, error) and `LOG_ENABLED` (true/false) in `cmd/main.go`.
*   **Logger Setup**: Initialize a global `slog.Logger` with a JSON handler (`slog.NewJSONHandler`) pointing to `os.Stdout`. Set the log level based on the configuration.

## 3. HTTP Logging Middleware
A new Gin middleware (`internal/adapters/http/middleware/logger.go`) will intercept all incoming requests.

### Trace ID Extraction
*   The middleware will look for an `X-Trace-Id` header.
*   If absent, it will generate a new UUID.
*   The `trace_id` will be attached to both the `gin.Context` and the underlying `context.Context` (via `c.Request = c.Request.WithContext(...)`).

### Incoming Request Log
Before passing the request to the next handler (`c.Next()`), the middleware will log an "Incoming Request" message containing:
*   `timestamp`
*   `method`
*   `path`
*   `host`
*   `header`
*   `body`: The request body will be read and subsequently restored to `c.Request.Body` using `io.NopCloser(bytes.NewBuffer(bodyBytes))` so it remains available for the handler.
*   `trace_id`

### Finish Request Log
After the handler finishes (`c.Next()`), the middleware will log a "Finish Request" message. To capture the response body and status code, a custom `gin.ResponseWriter` will be implemented. The log will contain:
*   All fields from the Incoming Request log.
*   `status_code`
*   `duration` (calculated using `time.Since()`).

## 4. Context Passing & Usecase Logging
To ensure the `trace_id` is available throughout the application:

### Interface Refactoring
*   All service interfaces in `internal/ports` and their implementations in `internal/application` will be updated to accept `ctx context.Context` as the first parameter.
*   All HTTP handlers will pass `c.Request.Context()` to the service methods.

### Logger Utility
*   Create a utility package (`pkg/logger/logger.go`).
*   Implement `logger.FromContext(ctx context.Context) *slog.Logger` which extracts the `trace_id` from the context and returns a `slog.Logger` instance augmented with `slog.String("trace_id", traceID)`.

### Usecase Integration
*   Every usecase method (e.g., `Register`, `Login`, `Checkout`) will utilize `logger.FromContext(ctx)` to log operations (at `info` or `debug` level), fulfilling the requirement that every usecase must have a log.

## 5. Scope & Risks
*   **Risk**: Logging sensitive data (e.g., passwords in the registration request body). **Mitigation**: The middleware should implement basic redaction or omission for sensitive fields in the request/response body if possible, though not explicitly required by the acceptance criteria, it is highly recommended. For this iteration, we will rely on standard JSON serialization but should add a note for future redaction.
*   **Risk**: Performance overhead of reading the request and response bodies. **Mitigation**: This is acceptable for the monitoring requirement, but large payloads (e.g., file uploads) might need to be truncated or skipped.
