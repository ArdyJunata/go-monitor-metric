# Grafana Init Design

## 1. Overview
Init Grafana via Docker Compose. Connect to Loki. Auto-provision 2 dashboards (Performance, Errors).

## 2. Docker Setup
* Target: `backend/internal/infrastructure/monitoring/docker-compose.yml`
* Service = `grafana`
* Image = `grafana/grafana:latest`
* Port = 3000:3000
* Volumes:
  * `./grafana/provisioning/datasources:/etc/grafana/provisioning/datasources`
  * `./grafana/provisioning/dashboards:/etc/grafana/provisioning/dashboards`
  * `./grafana/dashboards:/var/lib/grafana/dashboards`

## 3. Auto-Provisioning
* Data Source:
  * File = `grafana/provisioning/datasources/datasource.yml`
  * Default = Loki (http://loki:3100)
* Dashboards:
  * File = `grafana/provisioning/dashboards/dashboards.yml`
  * Path = `/var/lib/grafana/dashboards`

## 4. Dashboards (JSON)
* Performance (`performance.json`):
  * LogQL = `sum(rate({job="app"} | json | unwrap duration [5m])) by (path)`
  * Metrics = Latency
* Errors (`errors.json`):
  * LogQL = `sum(rate({job="app"} | json | status_code >= 400 [5m])) by (status_code)`
  * Metrics = HTTP response errors, Raw error logs

## 5. Execution Plan
Target = Junior Developer / Cheap Agent.
Detailed steps → writing-plans skill.
