# Grafana Init Implementation Plan

## Overview
Detailed, ordered task list to initialize Grafana via Docker Compose, connect to Loki, and auto-provision dashboards. Designed for execution by a low-cost agent.

## Task Summary

| Phase | Name | Tasks |
|-------|------|-------|
| 1 | Folder Structure | 1 |
| 2 | Docker Setup | 1 |
| 3 | Auto-Provisioning | 2 |
| 4 | Dashboard Configs | 2 |
| 5 | Verification | 1 |

---

## Phase 1: Folder Structure

### P1-001 — Create Grafana directories
- File: `backend/internal/infrastructure/monitoring/`
- Implement: Create the following directory structure:
  - `grafana/provisioning/datasources`
  - `grafana/provisioning/dashboards`
  - `grafana/dashboards`
- Depends on: None

---

## Phase 2: Docker Setup

### P2-001 — Update Docker Compose
- File: `backend/internal/infrastructure/monitoring/docker-compose.yml`
- Implement: Add the `grafana` service block under `services`:
  - `image: grafana/grafana:latest`
  - `ports: ["3000:3000"]`
  - `volumes:`
    - `./grafana/provisioning/datasources:/etc/grafana/provisioning/datasources`
    - `./grafana/provisioning/dashboards:/etc/grafana/provisioning/dashboards`
    - `./grafana/dashboards:/var/lib/grafana/dashboards`
  - `depends_on: [loki]`
- Depends on: P1-001

---

## Phase 3: Auto-Provisioning

### P3-001 — Provision Loki Datasource
- File: `backend/internal/infrastructure/monitoring/grafana/provisioning/datasources/datasource.yml`
- Implement: Create YAML file with standard Grafana datasource format:
  ```yaml
  apiVersion: 1
  datasources:
    - name: Loki
      type: loki
      access: proxy
      url: http://loki:3100
      isDefault: true
  ```
- Depends on: P1-001

### P3-002 — Provision Dashboard Provider
- File: `backend/internal/infrastructure/monitoring/grafana/provisioning/dashboards/dashboards.yml`
- Implement: Create YAML file to tell Grafana where to find JSON dashboards:
  ```yaml
  apiVersion: 1
  providers:
    - name: 'default'
      orgId: 1
      folder: ''
      type: file
      disableDeletion: false
      updateIntervalSeconds: 10
      options:
        path: /var/lib/grafana/dashboards
  ```
- Depends on: P1-001

---

## Phase 4: Dashboard Configs (JSON)

### P4-001 — Create Performance Dashboard
- File: `backend/internal/infrastructure/monitoring/grafana/dashboards/performance.json`
- Implement: Create a basic Grafana JSON dashboard object containing:
  - `title`: "Performance Dashboard"
  - `panels`: One timeseries panel for Latency.
    - `targets`: `[{ "expr": "sum(rate({job=\"app\"} | json | unwrap duration [5m])) by (path)", "datasource": {"type":"loki", "uid":"Loki"} }]`
- Depends on: P3-002

### P4-002 — Create Errors Dashboard
- File: `backend/internal/infrastructure/monitoring/grafana/dashboards/errors.json`
- Implement: Create a basic Grafana JSON dashboard object containing:
  - `title`: "Errors Dashboard"
  - `panels`: Two panels.
    - Panel 1: timeseries. `title`: "HTTP Errors". `targets`: `[{ "expr": "sum(rate({job=\"app\"} | json | status_code >= 400 [5m])) by (status_code)" }]`
    - Panel 2: logs. `title`: "Raw Error Logs". `targets`: `[{ "expr": "{job=\"app\"} | json | status_code >= 400" }]`
- Depends on: P3-002

---

## Phase 5: Verification

### P5-001 — Validate YAML
- File: `backend/internal/infrastructure/monitoring/docker-compose.yml`
- Implement: Run `docker compose config` in the monitoring directory to ensure the yaml is valid.
- Depends on: P2-001
