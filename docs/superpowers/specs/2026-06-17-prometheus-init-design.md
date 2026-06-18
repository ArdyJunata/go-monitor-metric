# Prometheus Init — Design Spec

**Date:** 2026-06-17  
**Task:** [BE] Init prometheus  
**Scope:** Instrument Gin HTTP layer with `prometheus/client_golang`; expose `/metrics`; add Prometheus + updated Grafana to Docker Compose; provision Grafana dashboards backed by Prometheus data.

---

## 1. Context & Goals

The existing stack uses Gin (HTTP), Loki + Promtail (log shipping), and Grafana (log dashboards).  
This task adds **Prometheus time-series metrics** to complement the log-based observability already in place.

**Required metrics (acceptance criteria):**

| Panel type | Metrics |
|---|---|
| Timeseries | RPS, p90, p95, p99 (combined graph) |
| Table | Same values as above |
| Timeseries | Average latency, p90, p95, p99 latency |
| Table | Same latency values |
| Single stat | Total RPS |
| Single stat | Error rate |
| Single stat | Success rate |
| Single stat | Error count |

---

## 2. Library Choice

**Selected: `github.com/prometheus/client_golang`** (official Prometheus Go client)

Alternatives considered:

| Option | Pros | Cons |
|---|---|---|
| `prometheus/client_golang` (direct) | Official, stable, full control over metric definitions | Slight boilerplate |
| `github.com/penglongli/gin-metrics` | Zero-config Gin plugin | Opinionated metric names, harder to customise |
| OpenTelemetry SDK | Future-proof, multi-backend | Over-engineered for this scope |

**Decision:** Use `prometheus/client_golang` directly. Define custom metrics in a dedicated `pkg/metrics` package. Instrument via a single Gin middleware. Keeps metric names consistent and fully owned.

---

## 3. Architecture

### 3.1 New files / directories

```
backend/
  pkg/
    metrics/
      metrics.go          <- defines & registers all Prometheus metrics
  internal/
    adapters/
      http/
        middleware/
          prometheus.go   <- Gin middleware: observe each request
        router.go         <- (modified) mount middleware + /metrics handler
  cmd/
    main.go               <- (modified) call metrics.Init() before NewRouter
  internal/
    infrastructure/
      monitoring/
        docker-compose.yml         <- (modified) add prometheus service
        prometheus.yml             <- Prometheus scrape config (new)
        grafana/
          provisioning/
            datasources/
              datasource.yml       <- (modified) add Prometheus datasource
            dashboards/
              dashboards.yml       <- (already exists, no change)
          dashboards/
            sneakfeet-prometheus.json  <- new Grafana dashboard (Prometheus)
```

### 3.2 Layer responsibilities

| Layer | Responsibility |
|---|---|
| `pkg/metrics` | Define + register Prometheus collectors (singleton). Zero business logic. |
| `middleware/prometheus.go` | Read `pkg/metrics` collectors; observe after each request. |
| `router.go` | Register middleware globally; mount `GET /metrics` handler. |
| `docker-compose.yml` | Add `prometheus` service scraping `:8080/metrics` |
| Grafana dashboard JSON | Query Prometheus with PromQL; display all required panels |

---

## 4. Metric Definitions

All metrics live in `pkg/metrics/metrics.go` under the namespace `sneakfeet`.

### 4.1 HTTP Request Duration Histogram

```
Name:      sneakfeet_http_request_duration_seconds
Type:      Histogram
Labels:    method, path, status_code
Buckets:   [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]
Purpose:   latency distribution -> p90, p95, p99, avg via PromQL
```

### 4.2 HTTP Requests Total Counter

```
Name:      sneakfeet_http_requests_total
Type:      Counter
Labels:    method, path, status_code
Purpose:   RPS (via rate()), total count, error count, success/error rate
```

### 4.3 HTTP Requests In-Flight Gauge

```
Name:      sneakfeet_http_requests_in_flight
Type:      Gauge
Labels:    method, path
Purpose:   current concurrency
```

**Label strategy:**
- `method` = HTTP verb (GET, POST, ...)
- `path` = route template from `c.FullPath()` (e.g., `/api/v1/products/:id`), NOT raw URL — prevents high cardinality
- `status_code` = numeric string (`"200"`, `"404"`, `"500"`)
- If `c.FullPath()` returns `""` (no route matched), use `"unknown"`

---

## 5. Middleware Design (`middleware/prometheus.go`)

Logic flow:

1. Record `start := time.Now()` and call `InFlight.Inc()`.
2. Call `c.Next()` (execute handler chain).
3. After return: `InFlight.Dec()`, read `c.Writer.Status()`, compute `duration`.
4. Call `RequestsTotal.Inc()` and `RequestDuration.Observe(duration)`.

Uses `c.FullPath()` for the `path` label — returns the route template (`:id` preserved), not the concrete URL value.

---

## 6. Router Changes (`router.go`)

1. Import `promhttp "github.com/prometheus/client_golang/prometheus/promhttp"`.
2. Add `r.Use(middleware.PrometheusMiddleware())` globally, after `middleware.Logger()`.
3. Add outside the `/api/v1` group:
   - `GET /metrics` -> `gin.WrapH(promhttp.Handler())`
   - `GET /health`  -> plain `200 ok` (convenience)

---

## 7. `pkg/metrics/metrics.go` Structure

Exports three package-level vars:
- `RequestDuration *prometheus.HistogramVec`
- `RequestsTotal   *prometheus.CounterVec`
- `InFlight        *prometheus.GaugeVec`

Exports one init function:
- `Init()` — creates all collectors and calls `prometheus.MustRegister(...)`. Called once from `main.go` before `NewRouter`.

---

## 8. `main.go` Change

Add `metrics.Init()` call after logger setup, before `NewRouter(...)`:

```
// After logger setup:
metrics.Init()

// Then as before:
r := httpAdapter.NewRouter(...)
```

---

## 9. Docker Compose Changes

Add `prometheus` service to `docker-compose.yml`:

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

Update `grafana` depends_on to include `prometheus`.

`prometheus.yml` scrape config:

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: sneakfeet
    static_configs:
      - targets: ["host.docker.internal:8080"]
```

The `host.docker.internal` alias reaches the Go app running on the host (outside Docker).

---

## 10. Grafana Datasource Update

Add second entry to `datasource.yml`:

```yaml
- name: Prometheus
  type: prometheus
  access: proxy
  url: http://prometheus:9090
  isDefault: false
```

Loki remains the default datasource (existing dashboards unaffected).

---

## 11. Grafana Dashboard (`sneakfeet-prometheus.json`)

Dashboard UID: `sneakfeet-prometheus`. All panels use the `Prometheus` datasource.

| # | Panel title | Type | Key PromQL |
|---|---|---|---|
| 1 | RPS & Percentiles | timeseries | `rate(sneakfeet_http_requests_total[1m])` + `histogram_quantile(0.9/0.95/0.99, rate(...bucket[5m]))` |
| 2 | RPS & Percentiles | table | Same queries, instant vector |
| 3 | Latency (avg + p90/95/99) | timeseries | `rate(...sum[5m])/rate(...count[5m])` for avg + quantile queries |
| 4 | Latency (avg + p90/95/99) | table | Same, instant |
| 5 | Total RPS | stat | `sum(rate(sneakfeet_http_requests_total[1m]))` |
| 6 | Error Rate | stat | `sum(rate(...{status_code=~"[45].."}[1m])) / sum(rate(...[1m]))` |
| 7 | Success Rate | stat | `sum(rate(...{status_code=~"2.."}[1m])) / sum(rate(...[1m]))` |
| 8 | Error Count | stat | `sum(increase(...{status_code=~"[45].."}[1h]))` |

**Error definition:** HTTP 4xx + 5xx.  
**Success definition:** HTTP 2xx.

---

## 12. Data Flow

```
Gin HTTP request
  -> Logger middleware
  -> PrometheusMiddleware (observe duration + count)
  -> route handler
  -> /metrics endpoint (promhttp.Handler)
  -> Prometheus scrapes every 15s
  -> Grafana queries Prometheus via PromQL
  -> Dashboard panels rendered
```

---

## 13. Error Handling

- `prometheus.MustRegister` panics on duplicate registration -> acceptable at startup; prevents silent metric loss.
- If `c.FullPath()` == `""`, label as `"unknown"` to avoid empty label.
- Middleware never returns an error; metric observation is best-effort (non-blocking).

---

## 14. Testing Notes

- `metrics.Init()` is testable by registering to a fresh `prometheus.NewRegistry()` in test setup.
- `PrometheusMiddleware` testable with `httptest.NewRecorder` + `gin.New()`: verify counter increments after request.
- No changes to existing handler tests required.

---

## 15. File Checklist (deliverables)

- [ ] `backend/pkg/metrics/metrics.go`
- [ ] `backend/internal/adapters/http/middleware/prometheus.go`
- [ ] `backend/internal/adapters/http/router.go` (modified)
- [ ] `backend/cmd/main.go` (add `metrics.Init()` call)
- [ ] `backend/internal/infrastructure/monitoring/prometheus.yml`
- [ ] `backend/internal/infrastructure/monitoring/docker-compose.yml` (modified)
- [ ] `backend/internal/infrastructure/monitoring/grafana/provisioning/datasources/datasource.yml` (modified)
- [ ] `backend/internal/infrastructure/monitoring/grafana/dashboards/sneakfeet-prometheus.json`
- [ ] `backend/go.mod` / `go.sum` (add `github.com/prometheus/client_golang`)

---

## 16. Out of Scope

- Alerting rules / Alertmanager
- Custom business metrics (order count, revenue)
- Push gateway
- TLS on `/metrics`
