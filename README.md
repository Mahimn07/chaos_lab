# CHAOS LAB

A **Go-first, language-agnostic chaos engineering control plane** built in five phases. Register authorised target apps, map their dependencies, inject bounded failures, observe impact, verify recovery, and inspect evidence-based reports.

> **Status:** **Phase 1 Complete** (target registration, minimal ownership auth, SSRF-safe health checks, ShopSphere demo target, React dashboard, OpenAPI, Docker Compose). Fault injection & experiment engine arrive in Phases 2–3.

---

## Architecture & Network Isolation

Databases and Docker networks are strictly isolated. **No `/var/run/docker.sock` is mounted.** `chaoslab-api` connects to `shopsphere_net` only to run allowlisted health probes.

```mermaid
flowchart LR
    UI["React + TS Dashboard<br/>:5173"]

    subgraph ChaosNet["chaoslab_net (Control Plane)"]
        API["Go API (Chi Modular Monolith)<br/>:8080"]
        CLDB[("chaoslab-postgres<br/>:5432")]
        API --> CLDB
    end

    subgraph ShopNet["shopsphere_net (Isolated Target)"]
        SSAPI["ShopSphere API (Go)<br/>:8090"]
        SSDB[("shopsphere-postgres<br/>:5433 -> :5432")]
        SSRD[("shopsphere-redis<br/>:6379")]
        SSAPI --> SSDB
        SSAPI --> SSRD
    end

    UI -->|"REST / Bearer Token"| API
    API -.->|"HTTP /readyz"| SSAPI
    API -.->|"TCP dial"| SSDB
    API -.->|"TCP dial"| SSRD
```

---

## Core Workflow (Auth + Health Check)

Every `/api/v1/*` request verifies the SHA-256 hashed Bearer token, checks project ownership, enforces the SSRF allowlist (at registration and again at dial time), and records an audit event.

```mermaid
sequenceDiagram
    actor Dev
    participant UI as Dashboard
    participant API as CHAOS LAB API
    participant DB as chaoslab-postgres
    participant SS as ShopSphere / Deps

    Dev->>UI: Register target & click Run Health Check
    UI->>API: GET /api/v1/targets/{id}/health (Bearer TOKEN)
    API->>DB: Verify token hash & project ownership
    API->>API: Validate hosts against SSRF allowlist
    API->>SS: Bounded HTTP GET (/readyz) & TCP dials
    SS-->>API: Status & latency (ms)
    API->>DB: Persist last_health_status + audit_event
    API-->>UI: 200 OK TargetHealthReport
```

---

## Database Schema (Control Plane)

Migration: [`migrations/00001_initial_schema.sql`](migrations/00001_initial_schema.sql). *(ShopSphere manages its own isolated `products`, `orders`, and `order_items` tables.)*

```mermaid
erDiagram
    USERS ||--o{ PROJECTS : owns
    USERS ||--o{ AUDIT_EVENTS : triggers
    PROJECTS ||--o{ TARGETS : groups
    PROJECTS ||--o{ AUDIT_EVENTS : records
    TARGETS ||--o{ TARGET_SERVICES : contains

    USERS {
        uuid id PK
        text email UK
        bytea api_token_hash
    }
    PROJECTS {
        uuid id PK
        uuid owner_user_id FK
        text name
    }
    TARGETS {
        uuid id PK
        uuid project_id FK
        text name
        text environment
        text integration_mode
        text base_url
        text last_health_status
    }
    TARGET_SERVICES {
        uuid id PK
        uuid target_id FK
        text name
        text service_type
        text protocol
        text host
        int port
        text last_health_status
    }
    AUDIT_EVENTS {
        uuid id PK
        uuid project_id FK
        uuid actor_user_id FK
        text action
        text outcome
        text request_id
    }
```

---

## Stack

- **Backend:** Go 1.24+, `net/http`, Chi v5, `pgx/v5`, `goose/v3` (embedded), `sqlc` layout, `log/slog`
- **Target App:** ShopSphere (isolated Go service + PostgreSQL 17 + Redis 7 + payment simulator)
- **Frontend:** React 19, TypeScript, Vite (`web/`)
- **Contract & Infra:** OpenAPI 3.1 (`api/openapi.yaml`), Docker Compose v2

---

## Quick Start (Phase 1)

**Prerequisites:** Go 1.24+, Node.js 20+, Docker Desktop + Compose v2 *(Windows PowerShell: use `npm.cmd` if `npm.ps1` is blocked).*

```powershell
# 1. Configure env (set your own CHAOSLAB_DEV_API_TOKEN, min 8 chars)
Copy-Item .env.example .env

# 2. Start CHAOS LAB + ShopSphere
docker compose up --build

# 3. Start dashboard (new terminal)
cd web
npm.cmd install
npm.cmd run dev
```

Open **`http://localhost:5173`**, connect with `CHAOSLAB_DEV_API_TOKEN`, create a project, and register **ShopSphere**:

- **Target:** `http://shopsphere-api:8090`, health path `/readyz`, mode `docker_compose`, env `local`
- **Services:**
  - `api` — `http` · `shopsphere-api:8090` · `/readyz`
  - `redis` — `tcp` · `shopsphere-redis:6379`
  - `postgres` — `tcp` · `shopsphere-postgres:5432`

Click **Run Health Check** to verify live connectivity and latency.

### Key Endpoints

| Service | Routes |
| --- | --- |
| **CHAOS LAB (`:8080`)** | `GET /healthz`, `GET /readyz`, `GET /api/v1/me`, `POST/GET /api/v1/projects`, `GET /api/v1/projects/{id}`, `GET /api/v1/projects/{id}/audit-events`, `POST/GET /api/v1/targets`, `GET /api/v1/targets/{id}`, `POST/GET /api/v1/targets/{id}/services`, `GET /api/v1/targets/{id}/health` |
| **ShopSphere (`:8090`)** | `GET /healthz`, `GET /readyz`, `GET /api/v1/products`, `GET/POST/DELETE /api/v1/carts/{cartID}...`, `POST /api/v1/checkout`, `GET /api/v1/orders/{orderID}` |

### Verify Without Docker

```powershell
go vet ./...; go build ./...; go test -v ./internal/security/...
Push-Location demo/shopsphere; go vet ./...; go build ./...; Pop-Location
Push-Location web; npm.cmd run build; Pop-Location
```

---

## Roadmap

| Phase | Goal | Status |
| --- | --- | --- |
| **1** | ShopSphere target, Go modular monolith, minimal auth, SSRF guard, health probes, React UI | **Complete** |
| **2** | Experiment engine, state machine, worker pool, leases, idempotency | Pending |
| **3** | `FaultInjector` interface, Toxiproxy, custom HTTP injector, emergency stop, reconciliation | Pending |
| **4** | Prometheus, OpenTelemetry, Grafana, SSE, before/during/after reports | Pending |
| **5** | Second target (**FinCore**), full RBAC/rate limits, load experiments, CI | Pending |

---

## Notes & Docs

- **SSRF guard:** Blocks non-allowlisted hosts, metadata/link-local IPs (`169.254.0.0/16`, `fe80::/10`), embedded URL credentials, and redirects.
- **Current limits:** Single dev token auth; TCP checks verify reachability only (`tcp_reachable`); fault injection arrives in Phase 3; live Compose run requires Docker Desktop.
- **Structure:** `cmd/api/` · `internal/` · `migrations/` · `api/openapi.yaml` · `demo/shopsphere/` · `web/` · `compose.yaml`
- **Living docs:** [`PROJECT_ARCHITECTURE.md`](PROJECT_ARCHITECTURE.md) · [`IMPLEMENTATION_STATUS.md`](IMPLEMENTATION_STATUS.md) · [`API_SPECIFICATION.md`](API_SPECIFICATION.md)
