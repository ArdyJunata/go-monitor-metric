# Implementation Plan: Grafana Metric Dashboard

**Date:** 2026-06-16
**Spec:** [docs/superpowers/specs/2026-06-16-grafana-metric-dashboard-design.md](../specs/2026-06-16-grafana-metric-dashboard-design.md)
**Branch:** `feat/grafana-metric-dashboard`

---

## Summary

Replace `errors.json` and `performance.json` with a single `metrics.json` Grafana dashboard.
No Go code changes. Only JSON + file deletions.

---

## Task Summary Table

| Phase | Name | Tasks |
|-------|------|-------|
| 1 | Delete old dashboards | 2 |
| 2 | Create metrics dashboard | 8 |
| 3 | Verify | 1 |
| **Total** | | **11** |

---

## Phase 1 — Delete Old Dashboards

### P1-001 — Delete errors.json
- **File:** `backend/internal/infrastructure/monitoring/grafana/dashboards/errors.json`
- **Action:** Delete the file entirely.
- **Why:** Replaced by `metrics.json`. Keeping it causes duplicate/redundant panels.
- **Depends on:** nothing

### P1-002 — Delete performance.json
- **File:** `backend/internal/infrastructure/monitoring/grafana/dashboards/performance.json`
- **Action:** Delete the file entirely.
- **Why:** Replaced by `metrics.json`.
- **Depends on:** nothing

---

## Phase 2 — Create metrics.json Dashboard

> All panels go inside a single file. Complete the full JSON in one step using the structure below.
> The Grafana grid is 24 columns wide. Y positions are cumulative (each panel adds its height to Y of next panel).

### P2-001 — Create metrics.json skeleton
- **File:** `backend/internal/infrastructure/monitoring/grafana/dashboards/metrics.json`
- **Action:** Create new file with the base Grafana dashboard JSON structure:

```json
{
  "annotations": { "list": [] },
  "editable": true,
  "fiscalYearStartMonth": 0,
  "graphTooltip": 0,
  "id": null,
  "links": [],
  "liveNow": false,
  "panels": [],
  "refresh": "30s",
  "schemaVersion": 39,
  "tags": ["sneakfeet"],
  "templating": { "list": [] },
  "time": { "from": "now-1h", "to": "now" },
  "timepicker": {},
  "timezone": "",
  "title": "SneakFeet Metrics",
  "uid": "metrics",
  "version": 1,
  "weekStart": ""
}
```

- **Depends on:** P1-001, P1-002

---

### P2-002 — Panel 1: Total RPS (Stat)
- **Add to:** `panels` array in `metrics.json`
- **Panel JSON:**

```json
{
  "id": 1,
  "type": "stat",
  "title": "Total RPS",
  "gridPos": { "h": 4, "w": 6, "x": 0, "y": 0 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "options": {
    "reduceOptions": { "calcs": ["lastNotNull"] },
    "orientation": "auto",
    "textMode": "auto",
    "colorMode": "background"
  },
  "fieldConfig": {
    "defaults": {
      "unit": "reqps",
      "thresholds": {
        "mode": "absolute",
        "steps": [
          { "color": "blue", "value": null }
        ]
      }
    }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json [1m]))",
      "queryType": "instant",
      "refId": "A"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-003 — Panel 2: Success Rate (Stat)
- **Add to:** `panels` array in `metrics.json`
- **Panel JSON:**

```json
{
  "id": 2,
  "type": "stat",
  "title": "Success Rate",
  "gridPos": { "h": 4, "w": 6, "x": 6, "y": 0 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "options": {
    "reduceOptions": { "calcs": ["lastNotNull"] },
    "orientation": "auto",
    "textMode": "auto",
    "colorMode": "background"
  },
  "fieldConfig": {
    "defaults": {
      "unit": "percentunit",
      "thresholds": {
        "mode": "absolute",
        "steps": [
          { "color": "red", "value": null },
          { "color": "yellow", "value": 0.95 },
          { "color": "green", "value": 0.99 }
        ]
      }
    }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status < 400 [1m])) / sum(rate({job=\"sneakfeet\"} | json [1m]))",
      "queryType": "instant",
      "refId": "A"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-004 — Panel 3: Error Rate (Stat)
- **Add to:** `panels` array in `metrics.json`
- **Panel JSON:**

```json
{
  "id": 3,
  "type": "stat",
  "title": "Error Rate",
  "gridPos": { "h": 4, "w": 6, "x": 12, "y": 0 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "options": {
    "reduceOptions": { "calcs": ["lastNotNull"] },
    "orientation": "auto",
    "textMode": "auto",
    "colorMode": "background"
  },
  "fieldConfig": {
    "defaults": {
      "unit": "percentunit",
      "thresholds": {
        "mode": "absolute",
        "steps": [
          { "color": "green", "value": null },
          { "color": "yellow", "value": 0.01 },
          { "color": "red", "value": 0.05 }
        ]
      }
    }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 400 [1m])) / sum(rate({job=\"sneakfeet\"} | json [1m]))",
      "queryType": "instant",
      "refId": "A"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-005 — Panel 4: Error Count (Stat)
- **Add to:** `panels` array in `metrics.json`
- **Panel JSON:**

```json
{
  "id": 4,
  "type": "stat",
  "title": "Error Count (1h)",
  "gridPos": { "h": 4, "w": 6, "x": 18, "y": 0 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "options": {
    "reduceOptions": { "calcs": ["lastNotNull"] },
    "orientation": "auto",
    "textMode": "auto",
    "colorMode": "background"
  },
  "fieldConfig": {
    "defaults": {
      "unit": "short",
      "thresholds": {
        "mode": "absolute",
        "steps": [
          { "color": "green", "value": null },
          { "color": "yellow", "value": 10 },
          { "color": "red", "value": 50 }
        ]
      }
    }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(count_over_time({job=\"sneakfeet\"} | json | status >= 400 [1h]))",
      "queryType": "instant",
      "refId": "A"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-006 — Panel 5: RPS by Status Group (Timeseries)
- **Add to:** `panels` array in `metrics.json`
- **gridPos:** `{ "h": 8, "w": 24, "x": 0, "y": 4 }`
- **Panel JSON:**

```json
{
  "id": 5,
  "type": "timeseries",
  "title": "RPS by Status Group",
  "gridPos": { "h": 8, "w": 24, "x": 0, "y": 4 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "fieldConfig": {
    "defaults": { "unit": "reqps" }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 200 | status < 300 [1m]))",
      "queryType": "range",
      "legendFormat": "2xx",
      "refId": "A"
    },
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 400 | status < 500 [1m]))",
      "queryType": "range",
      "legendFormat": "4xx",
      "refId": "B"
    },
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 500 [1m]))",
      "queryType": "range",
      "legendFormat": "5xx",
      "refId": "C"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-007 — Panel 6: RPS Summary (Table)
- **Add to:** `panels` array in `metrics.json`
- **gridPos:** `{ "h": 6, "w": 24, "x": 0, "y": 12 }`
- **Panel JSON:**

```json
{
  "id": 6,
  "type": "table",
  "title": "RPS Summary",
  "gridPos": { "h": 6, "w": 24, "x": 0, "y": 12 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "options": {
    "frameIndex": 0,
    "showHeader": true
  },
  "fieldConfig": {
    "defaults": { "unit": "reqps" }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 200 | status < 300 [1m]))",
      "queryType": "instant",
      "legendFormat": "2xx",
      "refId": "A"
    },
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 400 | status < 500 [1m]))",
      "queryType": "instant",
      "legendFormat": "4xx",
      "refId": "B"
    },
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "sum(rate({job=\"sneakfeet\"} | json | status >= 500 [1m]))",
      "queryType": "instant",
      "legendFormat": "5xx",
      "refId": "C"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-008 — Panel 7: Average Latency by Route (Timeseries)
- **Add to:** `panels` array in `metrics.json`
- **gridPos:** `{ "h": 8, "w": 24, "x": 0, "y": 18 }`
- **Panel JSON:**

```json
{
  "id": 7,
  "type": "timeseries",
  "title": "Average Latency by Route",
  "gridPos": { "h": 8, "w": 24, "x": 0, "y": 18 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "fieldConfig": {
    "defaults": { "unit": "s" }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "avg by (path) (avg_over_time({job=\"sneakfeet\"} | json | unwrap duration(duration) [1m]))",
      "queryType": "range",
      "legendFormat": "{{path}}",
      "refId": "A"
    }
  ]
}
```

- **Depends on:** P2-001

---

### P2-009 — Panel 8: Latency Summary (Table)
- **Add to:** `panels` array in `metrics.json`
- **gridPos:** `{ "h": 6, "w": 24, "x": 0, "y": 26 }`
- **Panel JSON:**

```json
{
  "id": 8,
  "type": "table",
  "title": "Latency Summary",
  "gridPos": { "h": 6, "w": 24, "x": 0, "y": 26 },
  "datasource": { "type": "loki", "uid": "Loki" },
  "options": {
    "frameIndex": 0,
    "showHeader": true
  },
  "fieldConfig": {
    "defaults": { "unit": "s" }
  },
  "targets": [
    {
      "datasource": { "type": "loki", "uid": "Loki" },
      "editorMode": "code",
      "expr": "avg by (path) (avg_over_time({job=\"sneakfeet\"} | json | unwrap duration(duration) [1m]))",
      "queryType": "instant",
      "legendFormat": "{{path}}",
      "refId": "A"
    }
  ]
}
```

- **Depends on:** P2-001

---

## Phase 3 — Verify

### P3-001 — Manual verification checklist
- **Action:** Start docker-compose and verify each panel loads correctly.
- **Commands:**
  ```bash
  cd backend/internal/infrastructure/monitoring
  docker-compose down
  docker-compose up -d
  ```
- **Open:** http://localhost:3000 (Grafana)
- **Login:** admin / admin
- **Go to:** Dashboards → SneakFeet Metrics

**Checklist:**
- [ ] Dashboard "SneakFeet Metrics" appears in sidebar
- [ ] Panel 1 (Total RPS) — shows a number, unit is `req/s`
- [ ] Panel 2 (Success Rate) — shows percentage, color changes by threshold
- [ ] Panel 3 (Error Rate) — shows percentage, color changes by threshold
- [ ] Panel 4 (Error Count) — shows integer count
- [ ] Panel 5 (RPS by Status Group) — shows 3 lines: 2xx, 4xx, 5xx
- [ ] Panel 6 (RPS Summary) — shows table with 3 rows
- [ ] Panel 7 (Avg Latency by Route) — shows lines per route path
- [ ] Panel 8 (Latency Summary) — shows table with route and latency columns
- [ ] No "No data" errors on any panel when traffic exists
- [ ] Old dashboards (Errors Dashboard, Performance Dashboard) are gone

- **Depends on:** P2-002 through P2-009 (all panels complete)

---

## Full metrics.json Assembly Reference

> The final `metrics.json` must have all 8 panels in the `panels` array, in order by ID (1–8).
> Each panel is a separate object in the array, separated by commas.

```
panels: [
  Panel 1 (P2-002),   ← stat: Total RPS
  Panel 2 (P2-003),   ← stat: Success Rate
  Panel 3 (P2-004),   ← stat: Error Rate
  Panel 4 (P2-005),   ← stat: Error Count
  Panel 5 (P2-006),   ← timeseries: RPS by Status Group
  Panel 6 (P2-007),   ← table: RPS Summary
  Panel 7 (P2-008),   ← timeseries: Avg Latency by Route
  Panel 8 (P2-009),   ← table: Latency Summary
]
```

---

## Grid Layout Reference

```
x=0       x=6       x=12      x=18      x=24
|---------|---------|---------|---------|
|  P1     |  P2     |  P3     |  P4     |  y=0, h=4
| Total   | Success | Error   | Error   |
| RPS     | Rate    | Rate    | Count   |
|---------|---------|---------|---------|
|         P5: RPS Timeseries            |  y=4, h=8
|                                       |
|---------------------------------------|
|         P6: RPS Table                 |  y=12, h=6
|---------------------------------------|
|         P7: Latency Timeseries        |  y=18, h=8
|                                       |
|---------------------------------------|
|         P8: Latency Table             |  y=26, h=6
|---------------------------------------|
```

---

## Notes for Executor

1. **Write the full metrics.json in one shot** — do not write it panel-by-panel as separate files.
   Build the complete JSON with all 8 panels in the `panels` array, then save the file once.

2. **JSON must be valid** — run `python -m json.tool metrics.json` or equivalent to validate before finishing.

3. **No Go code changes** — do not touch any `.go` files.

4. **No provisioning changes needed** — `dashboards.yml` and `datasource.yml` already point to the correct folders.

5. **LogQL status filters use integers** — `| status >= 400` works because `logger.go` logs `status` as an integer in JSON.

6. **Duration unit** — `unwrap duration(duration)` returns seconds. Use `"unit": "s"` in `fieldConfig`.
