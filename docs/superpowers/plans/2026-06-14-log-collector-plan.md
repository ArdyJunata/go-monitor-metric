# Implementation Plan: Log Collector Feature

This plan breaks down the Log Collector Design Spec (`2026-06-14-log-collector-design.md`) into ordered, atomic tasks following the required phases.

## Summary

| Phase | Name | Total Tasks |
|-------|------|-------------|
| 1 | Logger Updates | 1 |
| 2 | Infrastructure / Monitoring | 3 |
| 3 | Testing / Verification | 1 |

---

## Phase 1: Logger Updates

### P1-001 — Update Logger to write to file
- **File:** `backend/pkg/logger/logger.go`
- **Implement:** Update the logger initialization to use `io.MultiWriter` to write logs to both `os.Stdout` and a log file (e.g., `logs/app.log`). Ensure the `logs` directory is created if it does not exist before creating the file.
- **Depends on:** None

---

## Phase 2: Infrastructure / Monitoring

### P2-001 — Create Loki Configuration
- **File:** `backend/internal/infrastructure/monitoring/loki-config.yaml`
- **Implement:** Create a Loki configuration file defining the auth configuration, server port, and storage configurations (using filesystem or local storage for development).
- **Depends on:** None

### P2-002 — Create Promtail Configuration
- **File:** `backend/internal/infrastructure/monitoring/promtail-config.yaml`
- **Implement:** Create a Promtail configuration file to tail `logs/app.log` and push the logs to the Loki instance defined. Include appropriate scrape configs and labels.
- **Depends on:** None

### P2-003 — Create Docker Compose for Monitoring
- **File:** `backend/internal/infrastructure/monitoring/docker-compose.yml`
- **Implement:** Define services for Loki and Promtail. Mount the `loki-config.yaml` and `promtail-config.yaml` into their respective containers. Mount the application's `logs` directory into the Promtail container. Expose necessary ports.
- **Depends on:** P2-001, P2-002

---

## Phase 3: Testing / Verification

### P3-001 — Verify Log Collection
- **File:** `backend/`
- **Implement:** Start the monitoring stack using `docker-compose up -d`. Run the Go application to generate some logs, and verify that logs are successfully written to `logs/app.log` and accessible in Loki (e.g., checking Promtail logs or Loki API).
- **Depends on:** All previous tasks
