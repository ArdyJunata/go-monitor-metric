# Design Spec: Grafana Metric Dashboard

**Date:** 2026-06-16  
**Task:** [BE] Grafana Metric  
**Status:** Approved

---

## User Story

As a developer, I want to see metrics in the Grafana dashboard.

---

## Scope

Replace existing `errors.json` and `performance.json` dashboards with a single `metrics.json` dashboard covering all acceptance criteria.

> **Out of scope (deferred to task 2):** Prometheus integration and true histogram-based latency percentiles (p90/p95/p99). These require adding Prometheus + `/metrics` endpoint. Will be implemented in a separate task.

---

## Data Source

- **Type:** Loki (existing)
- **UID:** `Loki`
- **Log job label:** `job="sneakfeet"`
- **Log format:** JSON (parsed via `| json`)
- **Relevant log fields:**
  - `status` — HTTP status code (integer)
  - `duration` — request duration as Go duration string (e.g. `"2.536ms"`)
  - `path` — request URL path
  - `method` — HTTP method

No new data sources or Go code changes required.

---

## Dashboard

**File:** `backend/internal/infrastructure/monitoring/grafana/dashboards/metrics.json`  
**UID:** `metrics`  
**Title:** `SneakFeet Metrics`  
**Default time range:** `now-1h` to `now`

### Files Removed
- `grafana/dashboards/errors.json` — deleted
- `grafana/dashboards/performance.json` — deleted

---

## Panels

### Row 1 — Stat Panels (side by side, full width)

All stat panels use a `[1m]` rate window for current value and `[1h]` for counts.

#### Panel 1: Total RPS
- **Type:** stat
- **Query:**
  ```logql
  sum(rate({job="sneakfeet"} | json [1m]))
  ```
- **Unit:** `reqps` (requests/sec)

#### Panel 2: Success Rate
- **Type:** stat
- **Query:**
  ```logql
  sum(rate({job="sneakfeet"} | json | status < 400 [1m]))
  /
  sum(rate({job="sneakfeet"} | json [1m]))
  ```
- **Unit:** `percentunit` (0.0-1.0 shows as %)
- **Thresholds:** green >= 0.99, yellow >= 0.95, red < 0.95

#### Panel 3: Error Rate
- **Type:** stat
- **Query:**
  ```logql
  sum(rate({job="sneakfeet"} | json | status >= 400 [1m]))
  /
  sum(rate({job="sneakfeet"} | json [1m]))
  ```
- **Unit:** `percentunit`
- **Thresholds:** green <= 0.01, yellow <= 0.05, red > 0.05

#### Panel 4: Error Count
- **Type:** stat
- **Query:**
  ```logql
  sum(count_over_time({job="sneakfeet"} | json | status >= 400 [1h]))
  ```
- **Unit:** `short` (integer count)
- **Note:** Counts errors in the last 1 hour (static window, not affected by time range slider)

---

### Row 2 — RPS Timeseries + Table

#### Panel 5: RPS by Status Group (Timeseries)
- **Type:** timeseries
- **Title:** `RPS by Status Group`
- **Description:** Three lines showing requests/sec split by HTTP status class.
- **Queries:**
  - A — 2xx RPS: `sum(rate({job="sneakfeet"} | json | status >= 200 | status < 300 [1m]))`, Legend: `2xx`
  - B — 4xx RPS: `sum(rate({job="sneakfeet"} | json | status >= 400 | status < 500 [1m]))`, Legend: `4xx`
  - C — 5xx RPS: `sum(rate({job="sneakfeet"} | json | status >= 500 [1m]))`, Legend: `5xx`
- **Unit:** `reqps`

#### Panel 6: RPS Summary (Table)
- **Type:** table
- **Title:** `RPS Summary`
- **Queries:** Same A/B/C as Panel 5, `queryType: instant`
- **Columns:** Status Group, RPS

---

### Row 3 — Latency Timeseries + Table

> **Note:** Average latency only. p90/p95/p99 deferred to task 2 (requires Prometheus histogram).

#### Panel 7: Average Latency (Timeseries)
- **Type:** timeseries
- **Title:** `Average Latency by Route`
- **Query:**
  ```logql
  avg by (path) (avg_over_time({job="sneakfeet"} | json | unwrap duration(duration) [1m]))
  ```
- **Unit:** `s` (seconds — Loki unwrap duration returns seconds)

#### Panel 8: Latency Summary (Table)
- **Type:** table
- **Title:** `Latency Summary`
- **Query:** Same as Panel 7, `queryType: instant`
- **Columns:** Route (path), Avg Latency

---

## Layout

```
[ Stat: Total RPS ] [ Stat: Success Rate ] [ Stat: Error Rate ] [ Stat: Error Count ]
[ Timeseries: RPS by Status Group                                                   ]
[ Table: RPS Summary                                                                ]
[ Timeseries: Avg Latency by Route                                                  ]
[ Table: Latency Summary                                                            ]
```

Grid: 24 columns.
- Stat panels: 6 cols each (4 x 6 = 24)
- Other panels: 24 cols full width

---

## Implementation Notes

1. **Logger field:** `logger.go` emits `"duration"` as Go duration string. Loki `unwrap duration(duration)` parses correctly.
2. **Status filter in LogQL:** `| status >= 400` works because `status` is parsed as integer via `| json`.
3. **Rate window:** `[1m]` for RPS panels.
4. **No Go changes:** All panels derived from existing log structure.
5. **Provisioning:** Existing volume mounts pick up `metrics.json` automatically on container restart.

---

## Files Changed

| File | Action |
|------|--------|
| `backend/internal/infrastructure/monitoring/grafana/dashboards/errors.json` | Delete |
| `backend/internal/infrastructure/monitoring/grafana/dashboards/performance.json` | Delete |
| `backend/internal/infrastructure/monitoring/grafana/dashboards/metrics.json` | Create |

No other files modified.

---

## Future Work (Task 2)

Add Prometheus integration:
- Expose `/metrics` endpoint from Go using `prometheus/client_golang`
- Add `prometheus_http_request_duration_seconds` histogram with route labels
- Add Prometheus datasource to Grafana
- Extend `metrics.json` with true p90/p95/p99 panels using `histogram_quantile`
