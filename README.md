# CHAOS LAB

A Go-first, language-agnostic chaos engineering control plane and experiment engine built in five substantial phases.

> **Current Stage:** Phase 1 — Controlled target & platform foundation (no fault injection engine yet).

## Repository Layout

- `cmd/api/` — CHAOS LAB HTTP server entrypoint (composition root, graceful shutdown)
- `internal/config/` — typed environment configuration
- `internal/domain/` — entities, enums, domain errors (no HTTP/SQL imports)
- `internal/repository/` — persistence interfaces
- `internal/postgres/` — `pgxpool`, `goose` runner, `sqlc` queries (`queries/`), typed wrappers (`sqlc/`), repository impls
- `internal/security/` — minimal `Principal` auth boundary (SHA-256 hashed tokens) & SSRF allowlist guard
- `internal/targets/` — bounded HTTP/TCP health probe runner
- `internal/application/` — use cases enforcing ownership, allowlisting, and audit logging
- `internal/http/` — thin Chi router, middleware, DTOs, handlers
- `internal/observability/` — `log/slog` setup and `request_id` context helpers
- `migrations/` — versioned `goose` SQL migrations (embedded)
- `api/openapi.yaml` — OpenAPI 3.1 contract
- `demo/shopsphere/` — isolated demo e-commerce target (own Go module, Postgres, Redis, payment simulator)
- `web/` — React + TypeScript dashboard (Vite)
- `PROJECT_ARCHITECTURE.md`, `IMPLEMENTATION_STATUS.md`, `API_SPECIFICATION.md` — living docs

## Prerequisites

- Go 1.24+
- Node.js 20+ & npm (`npm.cmd` on Windows if script execution policy blocks `npm.ps1`)
- Docker Desktop + Docker Compose v2 (required to run the full isolated stack)
- Optional: `sqlc` and `goose` CLIs (`migrations` also run automatically on boot via embedded `goose/v3`)

## Quick Start (Docker Compose)

1. Copy `.env.example` to `.env` and set your own local `CHAOSLAB_DEV_API_TOKEN` (minimum 8 characters):
   ```powershell
   Copy-Item .env.example .env
   ```
2. Start CHAOS LAB + ShopSphere (separate Postgres & Redis instances):
   ```powershell
   docker compose up --build
   ```
3. Run the React dashboard locally:
   ```powershell
   cd web
   npm.cmd install
   npm.cmd run dev
   ```
   Open `http://localhost:5173`, enter your `CHAOSLAB_DEV_API_TOKEN`, create a project, and register **ShopSphere**:
   - Base URL: `http://shopsphere-api:8090`
   - Health Path: `/readyz`
   - Services:
     - `api` (`http`, `shopsphere-api:8090`, `/readyz`)
     - `redis` (`tcp`, `shopsphere-redis:6379`)
     - `postgres` (`tcp`, `shopsphere-postgres:5432`)
4. Click **Run Health Check** to execute allowlist-enforced HTTP/TCP probes.

## ShopSphere Smoke Test

```powershell
curl http://localhost:8090/readyz
curl http://localhost:8090/api/v1/products
```

## Security Notes (Phase 1)

- Never mount `/var/run/docker.sock` into CHAOS LAB.
- Targets and service hosts are strictly validated against `CHAOSLAB_ALLOWED_TARGET_HOSTS` both at registration and at dial time (`net.Dialer.Control`).
- Cloud metadata/link-local ranges (`169.254.0.0/16`, `fe80::/10`) are always blocked.
- API tokens are hashed with SHA-256 before persistence and never logged.
- TCP dependency checks explicitly report `tcp_reachable` (not deep database/Redis query health).
