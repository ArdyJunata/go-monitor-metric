# Log Collector Design

## Architecture
- Loki and Promtail run in Docker Compose.
- App writes logs to `stdout` and `logs/app.log`.
- Promtail tails `logs/app.log` and pushes to Loki.

## Components
1. `backend/internal/infrastructure/monitoring/docker-compose.yml`: Services setup.
2. `backend/internal/infrastructure/monitoring/loki-config.yaml`: Loki config.
3. `backend/internal/infrastructure/monitoring/promtail-config.yaml`: Promtail config.
4. `backend/pkg/logger/logger.go`: Update slog to use `io.MultiWriter(os.Stdout, file)`.

## Execution Plan
Targeted for Junior Developer / Cheap Agent.
Detailed steps will be created via planner.
