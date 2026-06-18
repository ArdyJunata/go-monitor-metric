# Prometheus Init — Code Review

**Date:** 2026-06-18  
**Spec:** `docs/superpowers/specs/2026-06-17-prometheus-init-design.md`  
**Plan:** `docs/superpowers/plans/2026-06-17-prometheus-init-plan.md`  
**Reviewer:** Reviewer Agent

---

## Build Status

| Check | Result |
|---|---|
| `go build ./...` | ✅ PASS |
| `go vet ./...` | ✅ PASS |

---

## Layer Review

### Metrics Package (`pkg/metrics/metrics.go`) ✅

All three collectors defined with exact names, namespace, labels, and bucket set from spec:

| Collector | Name | Type | Labels | Status |
|---|---|---|---|---|
| `RequestDuration` | `sneakfeet_http_request_duration_seconds` | HistogramVec | method, path, status_code | ✅ |
| `RequestsTotal` | `sneakfeet_http_requests_total` | CounterVec | method, path, status_code | ✅ |
| `InFlight` | `sneakfeet_http_requests_in_flight` | GaugeVec | method, path | ✅ |

- Histogram buckets: `[0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]` ✅ (matches spec §4.1 exactly)
- `Init()` creates all collectors, assigns to package-level vars, calls `prometheus.MustRegister(...)` ✅
- Exported symbols match spec §7 exactly ✅

### Middleware (`internal/adapters/http/middleware/prometheus.go`) ✅

Logic flow verified against spec §5 and plan P3-001:

1. ✅ `path := c.FullPath()` resolved before `c.Next()`
2. ✅ Fallback to `"unknown"` when `c.FullPath() == ""`
3. ✅ `InFlight.Inc()` called before `c.Next()`
4. ✅ `start := time.Now()` captured before `c.Next()`
5. ✅ `c.Next()` invoked
6. ✅ `elapsed := time.Since(start).Seconds()` computed after return
7. ✅ `InFlight.Dec()` called after handler chain completes
8. ✅ `status := strconv.Itoa(c.Writer.Status())` formats status code as numeric string
9. ✅ `RequestsTotal.WithLabelValues(method, path, status).Inc()`
10. ✅ `RequestDuration.WithLabelValues(method, path, status).Observe(elapsed)`

Correct imports: `strconv`, `time`, `github.com/gin-gonic/gin`, `sneakfeet/pkg/metrics` ✅

### Router (`internal/adapters/http/router.go`) ✅

- ✅ `import promhttp "github.com/prometheus/client_golang/prometheus/promhttp"` present
- ✅ `import "net/http"` present
- ✅ `r.Use(middleware.PrometheusMiddleware())` registered **after** `r.Use(middleware.Logger())`
- ✅ `r.GET("/metrics", gin.WrapH(promhttp.Handler()))` mounted at top-level (outside `/api/v1`)
- ✅ `r.GET("/health", ...)` returns `http.StatusOK` with body `"ok"`
- ✅ All existing `/api/v1` routes untouched

### Main Entry Point (`cmd/main.go`) ✅

- ✅ `"sneakfeet/pkg/metrics"` imported
- ✅ `metrics.Init()` called after logger setup, before `store.NewMemoryStore()` and `NewRouter(...)` — correct ordering per spec §8

### Prometheus Configuration (`monitoring/prometheus.yml`) ✅

- ✅ `global.scrape_interval: 15s` — matches spec §9
- ✅ `job_name: sneakfeet` — correct job name
- ✅ `targets: ["host.docker.internal:8080"]` — correct host alias for Docker-to-host reach

### Docker Compose (`monitoring/docker-compose.yml`) ✅

- ✅ `prometheus` service added with `image: prom/prometheus:latest`
- ✅ Port `9090:9090` exposed
- ✅ `./prometheus.yml:/etc/prometheus/prometheus.yml` volume mounted
- ✅ `extra_hosts: ["host.docker.internal:host-gateway"]` present for Linux compatibility
- ✅ `grafana.depends_on` includes both `loki` and `prometheus`

### Grafana Datasource (`datasource.yml`) ✅

- ✅ Loki datasource present with `isDefault: true` (existing dashboards unaffected)
- ✅ Prometheus datasource added with `type: prometheus`, `url: http://prometheus:9090`, `isDefault: false`

### Grafana Dashboard (`sneakfeet-prometheus.json`) ✅

Dashboard top-level structure:

| Field | Value | Status |
|---|---|---|
| `uid` | `"sneakfeet-prometheus"` | ✅ |
| `title` | `"SneakFeet — Prometheus Metrics"` | ✅ |
| `schemaVersion` | `36` | ✅ |
| `time` | `{"from":"now-1h","to":"now"}` | ✅ |
| `refresh` | `"30s"` | ✅ |
| `templating` | `{"list":[]}` | ✅ |

---

## Acceptance Criteria — All 8 Panels

| # | Criteria | Type | Status | Notes |
|---|---|---|---|---|
| 1 | RPS & Percentiles (combined graph) | timeseries | ✅ | RPS + p90/p95/p99 in 4 targets |
| 2 | RPS & Percentiles (table) | table | ✅ | Same queries with `instant:true` |
| 3 | Latency avg + p90/p95/p99 | timeseries | ✅ | avg via sum/count ratio + 3 quantiles |
| 4 | Latency avg + p90/p95/p99 (table) | table | ✅ | Same queries with `instant:true`, unit `"s"` |
| 5 | Total RPS | stat | ✅ | `sum(rate(...[1m]))`, unit: `"short"` |
| 6 | Error Rate | stat | ✅ | 4xx+5xx rate/total, unit: `"percentunit"` |
| 7 | Success Rate | stat | ✅ | 2xx rate/total, unit: `"percentunit"` |
| 8 | Error Count | stat | ✅ | `increase(...[1h])`, unit: `"short"` |

**PromQL Correctness:**

- Panel 1 RPS: `sum(rate(sneakfeet_http_requests_total[1m]))` ✅
- Panel 1 p90/95/99: `histogram_quantile(0.9x, sum by (le) (rate(..._bucket[5m])))` ✅
- Panel 3 avg latency: `sum(rate(..._sum[5m])) / sum(rate(..._count[5m]))` ✅
- Panel 5 Total RPS: `sum(rate(sneakfeet_http_requests_total[1m]))` ✅
- Panel 6 Error Rate: `sum(rate(...{status_code=~"[45].."}[1m])) / sum(rate(...[1m]))` ✅ (4xx+5xx per spec §11)
- Panel 7 Success Rate: `sum(rate(...{status_code=~"2.."}[1m])) / sum(rate(...[1m]))` ✅ (2xx per spec §11)
- Panel 8 Error Count: `sum(increase(...{status_code=~"[45].."}[1h]))` ✅

**Unit assignments match spec plan P6-004:**

- Panels 6, 7 (rate/ratio): `"percentunit"` ✅
- Panels 5, 8 (count/RPS): `"short"` ✅
- Panels 3, 4 (latency timeseries/table): `"s"` ✅

---

## Dependency Verification (`go.mod`) ✅

| Dependency | Version | Status |
|---|---|---|
| `github.com/prometheus/client_golang` | `v1.23.2` | ✅ |
| `github.com/beorn7/perks` | `v1.0.1` | ✅ (transitive) |
| `github.com/cespare/xxhash/v2` | `v2.3.0` | ✅ (transitive) |
| `github.com/prometheus/client_model` | `v0.6.2` | ✅ (transitive) |
| `github.com/prometheus/common` | `v0.66.1` | ✅ (transitive) |
| `github.com/prometheus/procfs` | `v0.16.1` | ✅ (transitive) |

---

## Issues Found & Fixed

No bugs were found. No fixes were required.

---

## Remaining Issues

None.

---

## File Checklist

| # | File | Status |
|---|------|--------|
| 1 | `backend/pkg/metrics/metrics.go` | ✅ Correct |
| 2 | `backend/internal/adapters/http/middleware/prometheus.go` | ✅ Correct |
| 3 | `backend/internal/adapters/http/router.go` | ✅ Correct |
| 4 | `backend/cmd/main.go` | ✅ Correct |
| 5 | `backend/internal/infrastructure/monitoring/prometheus.yml` | ✅ Correct |
| 6 | `backend/internal/infrastructure/monitoring/docker-compose.yml` | ✅ Correct |
| 7 | `backend/internal/infrastructure/monitoring/grafana/provisioning/datasources/datasource.yml` | ✅ Correct |
| 8 | `backend/internal/infrastructure/monitoring/grafana/dashboards/sneakfeet-prometheus.json` | ✅ Correct |
| 9 | `backend/go.mod` / `go.sum` | ✅ Correct |

---

## Verdict

**APPROVED** ✅

All acceptance criteria satisfied:
- `go build ./...` passes with zero errors
- All 3 Prometheus collectors defined with correct names, types, labels, and buckets
- Gin middleware correctly instruments every request (in-flight gauge, duration histogram, request counter)
- `/metrics` and `/health` endpoints mounted at top-level outside `/api/v1`
- `metrics.Init()` called at the correct startup position in `main.go`
- Docker Compose Prometheus service correctly configured with `host.docker.internal` for host-to-container scraping
- Grafana datasource provisioned with Loki remaining default, Prometheus added as secondary
- All 8 Grafana dashboard panels implemented with correct types, PromQL queries, and unit configurations
- Error definition (4xx+5xx) and success definition (2xx) match spec §11
