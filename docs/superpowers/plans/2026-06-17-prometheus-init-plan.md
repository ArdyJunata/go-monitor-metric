# Prometheus Init — Implementation Plan

**Spec:** `docs/superpowers/specs/2026-06-17-prometheus-init-design.md`  
**Date:** 2026-06-17  
**Task:** [BE] Init prometheus  
**Planner:** Planner Agent  

---

## Summary

This plan instruments the existing SneakFeet Gin HTTP layer with `prometheus/client_golang`, exposes a `/metrics` endpoint, wires a Prometheus scrape service into Docker Compose, and provisions a Grafana dashboard backed by Prometheus data. All tasks are ordered so that no task depends on future work.

---

## Task Summary Table

| Phase | Name                        | Tasks |
|-------|-----------------------------|-------|
| 1     | Dependency Addition         | 1     |
| 2     | Metrics Package             | 1     |
| 3     | Prometheus Middleware       | 1     |
| 4     | Router Wiring               | 1     |
| 5     | Main Entry Point            | 1     |
| 6     | Infrastructure (Docker/Prometheus/Grafana) | 4 |
| 7     | Build Verification          | 1     |
| **Total** |                         | **10** |

---

## Phase 1 — Dependency Addition

Add the official Prometheus Go client library to `go.mod` / `go.sum`.

---

### P1-001 — Add `prometheus/client_golang` dependency

- **File:** `backend/go.mod` (modified) + `backend/go.sum` (auto-updated)
- **Action:** Run `go get github.com/prometheus/client_golang@latest` from the `backend/` directory.
- **Expected result in `go.mod`:**
  - A new `require` entry for `github.com/prometheus/client_golang vX.Y.Z`
  - Indirect entries for its transitive deps (e.g. `github.com/beorn7/perks`, `github.com/cespare/xxhash`, `github.com/prometheus/client_model`, `github.com/prometheus/common`, `github.com/prometheus/procfs`)
- **Verification:** `go mod tidy` passes; `go.sum` is updated with new checksums.
- **Depends on:** nothing

---

## Phase 2 — Metrics Package

Create the dedicated `pkg/metrics` package that defines and registers all Prometheus collectors as package-level singletons. This package has zero business logic; it only declares metric types and wires them into the default registry.

---

### P2-001 — Create `pkg/metrics/metrics.go`

- **File:** `backend/pkg/metrics/metrics.go` (new)
- **Package name:** `metrics`
- **Implement the following exported symbols:**

```go
// Package-level collector vars (set by Init, read by middleware)
var RequestDuration *prometheus.HistogramVec
var RequestsTotal   *prometheus.CounterVec
var InFlight        *prometheus.GaugeVec

// Init creates and registers all collectors.
// Must be called exactly once at startup (panics on duplicate registration).
func Init()
```

- **Metric specifications:**

  | Var | Name | Type | Labels | Buckets |
  |-----|------|------|--------|---------|
  | `RequestDuration` | `sneakfeet_http_request_duration_seconds` | HistogramVec | `method`, `path`, `status_code` | `[0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]` |
  | `RequestsTotal` | `sneakfeet_http_requests_total` | CounterVec | `method`, `path`, `status_code` | — |
  | `InFlight` | `sneakfeet_http_requests_in_flight` | GaugeVec | `method`, `path` | — |

- **`Init()` logic:**
  1. Create each collector via `prometheus.NewHistogramVec`, `prometheus.NewCounterVec`, `prometheus.NewGaugeVec`.
  2. Assign to the package-level vars.
  3. Call `prometheus.MustRegister(RequestDuration, RequestsTotal, InFlight)`.

- **Label strategy note (for coder):**
  - `method` = HTTP verb (uppercase)
  - `path` = route template from `c.FullPath()`; fallback to `"unknown"` if empty
  - `status_code` = numeric string (e.g. `"200"`, `"404"`)

- **Depends on:** P1-001

---

## Phase 3 — Prometheus Middleware

Create the Gin middleware that observes every request using the collectors from `pkg/metrics`. Placed in the existing `middleware/` package alongside `auth.go`, `errors.go`, and `logger.go`.

---

### P3-001 — Create `middleware/prometheus.go`

- **File:** `backend/internal/adapters/http/middleware/prometheus.go` (new)
- **Package name:** `middleware`
- **Implement:**

```go
// PrometheusMiddleware returns a Gin HandlerFunc that:
//   1. Resolves the route template via c.FullPath() (falls back to "unknown").
//   2. Increments InFlight gauge before c.Next().
//   3. Records start time.
//   4. Calls c.Next().
//   5. After return: decrements InFlight, reads c.Writer.Status(),
//      formats status_code as string, computes elapsed seconds,
//      calls RequestsTotal.WithLabelValues(...).Inc() and
//      RequestDuration.WithLabelValues(...).Observe(elapsed).
func PrometheusMiddleware() gin.HandlerFunc
```

- **Logic flow (sequential, within the returned handler):**
  1. `path := c.FullPath(); if path == "" { path = "unknown" }`
  2. `method := c.Request.Method`
  3. `metrics.InFlight.WithLabelValues(method, path).Inc()`
  4. `start := time.Now()`
  5. `c.Next()`
  6. `elapsed := time.Since(start).Seconds()`
  7. `status := strconv.Itoa(c.Writer.Status())`
  8. `metrics.InFlight.WithLabelValues(method, path).Dec()`
  9. `metrics.RequestsTotal.WithLabelValues(method, path, status).Inc()`
  10. `metrics.RequestDuration.WithLabelValues(method, path, status).Observe(elapsed)`

- **Imports needed:** `"strconv"`, `"time"`, `"github.com/gin-gonic/gin"`, `"sneakfeet/pkg/metrics"`
- **Depends on:** P2-001

---

## Phase 4 — Router Wiring

Modify the existing `router.go` to:
1. Register `PrometheusMiddleware` globally (after the existing `Logger()` middleware).
2. Mount `GET /metrics` using `gin.WrapH(promhttp.Handler())`.
3. Mount `GET /health` as a plain 200 OK convenience endpoint.

---

### P4-001 — Modify `router.go`

- **File:** `backend/internal/adapters/http/router.go` (modified)
- **Changes:**
  1. Add imports:
     - `promhttp "github.com/prometheus/client_golang/prometheus/promhttp"`
     - `"net/http"` (for health handler inline)
  2. After `r.Use(middleware.Logger())`, add:
     ```
     r.Use(middleware.PrometheusMiddleware())
     ```
  3. Before the `api := r.Group("/api/v1")` block (i.e. at the top-level router, outside API group), add:
     ```
     r.GET("/metrics", gin.WrapH(promhttp.Handler()))
     r.GET("/health", func(c *gin.Context) {
         c.String(http.StatusOK, "ok")
     })
     ```
- **No changes** to the existing `/api/v1` route groups or handler wiring.
- **Depends on:** P3-001

---

## Phase 5 — Main Entry Point

Add a single `metrics.Init()` call in `cmd/main.go` after the logger is set up and before `NewRouter` is called. This ensures metrics are registered before any request can arrive.

---

### P5-001 — Modify `cmd/main.go`

- **File:** `backend/cmd/main.go` (modified)
- **Changes:**
  1. Add import: `"sneakfeet/pkg/metrics"`
  2. After the logger setup block (after `defer logCloser.Close()`, line 47) and before step 2 (`s := store.NewMemoryStore()`, line 50), insert:
     ```
     // Initialize Prometheus metrics (must run before NewRouter)
     metrics.Init()
     ```
- **Exact insertion point:** After line 47 (`defer logCloser.Close()`), before line 50 (`s := store.NewMemoryStore()`).
- **No other changes** to `main.go`.
- **Depends on:** P2-001

---

## Phase 6 — Infrastructure (Docker Compose, Prometheus, Grafana)

Four sub-tasks cover the monitoring stack configuration. None of these tasks depend on each other but all require the Go-layer tasks (P1-P5) to be complete for an end-to-end working system.

---

### P6-001 — Create `prometheus.yml` scrape config

- **File:** `backend/internal/infrastructure/monitoring/prometheus.yml` (new)
- **Content:**

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: sneakfeet
    static_configs:
      - targets: ["host.docker.internal:8080"]
```

- **Notes:**
  - `host.docker.internal` resolves to the Docker host's IP, reaching the Go app running outside Docker on port 8080.
  - The `extra_hosts` entry in `docker-compose.yml` (P6-002) is required for this alias to work on Linux hosts.
- **Depends on:** nothing

---

### P6-002 — Modify `docker-compose.yml` — add Prometheus service

- **File:** `backend/internal/infrastructure/monitoring/docker-compose.yml` (modified)
- **Changes:**
  1. Add new service `prometheus` after the `promtail` service block:
     ```yaml
     prometheus:
       image: prom/prometheus:latest
       ports:
         - "9090:9090"
       volumes:
         - ./prometheus.yml:/etc/prometheus/prometheus.yml
       extra_hosts:
         - "host.docker.internal:host-gateway"
     ```
  2. Update the `grafana` service `depends_on` to include `prometheus`:
     ```yaml
     depends_on:
       - loki
       - prometheus
     ```
- **Depends on:** P6-001 (references `./prometheus.yml`)

---

### P6-003 — Modify `datasource.yml` — add Prometheus datasource

- **File:** `backend/internal/infrastructure/monitoring/grafana/provisioning/datasources/datasource.yml` (modified)
- **Current state:** Contains only the Loki datasource entry.
- **Replace entire file content with:**

```yaml
apiVersion: 1
datasources:
  - name: Loki
    type: loki
    access: proxy
    url: http://loki:3100
    isDefault: true

  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    isDefault: false
```

- **Important:** Loki remains `isDefault: true` so existing Loki-backed dashboards are unaffected.
- **Depends on:** P6-002 (Prometheus service must exist in compose for the URL to resolve at runtime)

---

### P6-004 — Create Grafana dashboard `sneakfeet-prometheus.json`

- **File:** `backend/internal/infrastructure/monitoring/grafana/dashboards/sneakfeet-prometheus.json` (new)
- **Dashboard UID:** `sneakfeet-prometheus`
- **Datasource for all panels:** `Prometheus`
- **Required panels (8 total):**

  | Panel # | Title | Type | Primary PromQL |
  |---------|-------|------|----------------|
  | 1 | RPS & Percentiles | timeseries | `rate(sneakfeet_http_requests_total[1m])` + `histogram_quantile(0.9, rate(sneakfeet_http_request_duration_seconds_bucket[5m]))` + p95 + p99 |
  | 2 | RPS & Percentiles | table | Same queries as Panel 1 as instant vectors |
  | 3 | Latency (avg + p90/95/99) | timeseries | `rate(sneakfeet_http_request_duration_seconds_sum[5m]) / rate(sneakfeet_http_request_duration_seconds_count[5m])` + quantile 0.9/0.95/0.99 |
  | 4 | Latency (avg + p90/95/99) | table | Same as Panel 3 as instant vectors |
  | 5 | Total RPS | stat | `sum(rate(sneakfeet_http_requests_total[1m]))` |
  | 6 | Error Rate | stat | `sum(rate(sneakfeet_http_requests_total{status_code=~"[45].."}[1m])) / sum(rate(sneakfeet_http_requests_total[1m]))` |
  | 7 | Success Rate | stat | `sum(rate(sneakfeet_http_requests_total{status_code=~"2.."}[1m])) / sum(rate(sneakfeet_http_requests_total[1m]))` |
  | 8 | Error Count | stat | `sum(increase(sneakfeet_http_requests_total{status_code=~"[45].."}[1h]))` |

- **Dashboard JSON structure requirements:**
  - Top-level fields: `uid`, `title`, `schemaVersion`, `version`, `panels`, `templating`, `time`, `refresh`
  - `title`: `"SneakFeet — Prometheus Metrics"`
  - `schemaVersion`: `36`
  - `time`: `{"from": "now-1h", "to": "now"}`
  - `refresh`: `"30s"`
  - Each panel needs: `id`, `title`, `type` (`timeseries` / `table` / `stat`), `datasource: { type: "prometheus", uid: "Prometheus" }`, `targets` (list of PromQL queries with `refId`)
  - Stat panels: `fieldConfig.defaults.unit` = `"percentunit"` for rate/ratio panels (Panels 6 & 7), `"short"` for count and RPS panels (Panels 5 & 8)

- **Depends on:** P6-003 (Prometheus datasource must be provisioned before dashboard can query it)

---

## Phase 7 — Build Verification

Confirm all Go code compiles and no import or type errors exist.

---

### P7-001 — Run build and vet checks

- **File:** N/A (shell commands, run from `backend/`)
- **Actions:**
  ```bash
  go build ./...
  go vet ./...
  ```
- **Expected result:** Zero errors for both commands.
- **If `go build` fails:** Fix any import paths, missing types, or unused imports before marking this task complete.
- **Depends on:** P1-001, P2-001, P3-001, P4-001, P5-001

---

## Ordered Task Dependency Graph

```
P1-001 (go get prometheus)
  └── P2-001 (pkg/metrics/metrics.go)
        ├── P3-001 (middleware/prometheus.go)
        │     └── P4-001 (router.go — mount middleware + /metrics + /health)
        │
        └── P5-001 (cmd/main.go — call metrics.Init())

P6-001 (prometheus.yml)
  └── P6-002 (docker-compose.yml — add prometheus service)
        └── P6-003 (datasource.yml — add Prometheus datasource)
              └── P6-004 (sneakfeet-prometheus.json — Grafana dashboard)

P7-001 (go build ./... && go vet ./...)
  Depends on: P1-001, P2-001, P3-001, P4-001, P5-001
```

---

## File Checklist

| # | File | Action | Phase |
|---|------|---------|-------|
| 1 | `backend/go.mod` | Modified — add `prometheus/client_golang` | P1 |
| 2 | `backend/go.sum` | Auto-updated by `go get` / `go mod tidy` | P1 |
| 3 | `backend/pkg/metrics/metrics.go` | New | P2 |
| 4 | `backend/internal/adapters/http/middleware/prometheus.go` | New | P3 |
| 5 | `backend/internal/adapters/http/router.go` | Modified | P4 |
| 6 | `backend/cmd/main.go` | Modified — add `metrics.Init()` | P5 |
| 7 | `backend/internal/infrastructure/monitoring/prometheus.yml` | New | P6 |
| 8 | `backend/internal/infrastructure/monitoring/docker-compose.yml` | Modified | P6 |
| 9 | `backend/internal/infrastructure/monitoring/grafana/provisioning/datasources/datasource.yml` | Modified | P6 |
| 10 | `backend/internal/infrastructure/monitoring/grafana/dashboards/sneakfeet-prometheus.json` | New | P6 |

---

## Out of Scope (per spec §16)

- Alerting rules / Alertmanager
- Custom business metrics (order count, revenue)
- Push gateway
- TLS on `/metrics`
