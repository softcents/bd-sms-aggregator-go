# SMS Whiteinfo BD

High-throughput SMS aggregation, billing, and reseller platform built with **Go Fiber v3** microservices, **SvelteKit 2 + Svelte 5 + Tailwind CSS v4**, and **PostgreSQL**.

## Architecture

| Service | Directory | Default Bind | API Prefix |
| :--- | :--- | :--- | :--- |
| **Superman (Admin) API** | `superman-api/` | `127.0.0.1:8081` | `/api/v1/superman/*` |
| **Customer & Developer API** | `customer-api/` | `127.0.0.1:8082` | `/api/v1/customer/*`, `/api/v1/*` |
| **SP (Reseller) API** | `sp-api/` | `127.0.0.1:8083` | `/api/v1/sp/*` |
| **Web Frontend (SPA)** | `frontend/` | Static (`build/`) | Served via Nginx |
| **Database** | `database/` | `127.0.0.1:5432` | PostgreSQL (`pgsql`) |

## Quick Build

```bash
# 1. Build Go microservices
./build.sh

# 2. Build static SvelteKit frontend
cd frontend && npm ci && npm run build
```

## Deployment & Operations

- **Environment templates:** `deploy/*.env.template`
- **PostgreSQL schema:** `database/schema_pgsql.sql`
- **Service units:** `deploy/systemd/` and `deploy/aapanel/supervisor.conf`
- **Nginx config:** `deploy/nginx/sms.whiteinfobd.com.conf`
- **Deploy / Verify / Rollback:** `./deploy/deploy.sh {install <dir> | verify | rollback}`
