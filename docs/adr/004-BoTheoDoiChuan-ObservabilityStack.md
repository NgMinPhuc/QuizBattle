# 004 — Observability: OpenTelemetry with Prometheus, Loki, Tempo and Grafana

- **Date:** 2026-12-28
- **Status:** Accepted for dev; production follows once its services have code

## Context
The first plan had only Prometheus and Grafana, and searching logs by `request_id`. The user wants the setup the industry commonly uses.

## Decision
- Services send traces and logs over OTLP to the OpenTelemetry Collector, which forwards them to Tempo and Loki.
- Prometheus scrapes `/metrics` from services and from the PostgreSQL and Redis exporters.
- Grafana is the only place to look; a log line links to its trace.
- In dev the whole group starts separately with `make obs`.

## Not used
- **Mimir:** long-term metrics across many machines; one Prometheus is enough here.
- **Asynqmon:** only for Asynq, the project uses River.
- **pgAdmin:** Adminer does the same job and is much lighter; it is the database browser in dev.
- **Meilisearch:** quiz search is per owner; a public library would start with `pg_trgm`.

## Consequences
- Seven more containers, too heavy to keep running on the current laptop all the time.
- The rule about never logging passwords, tokens, PINs or chat content also covers trace attributes.
