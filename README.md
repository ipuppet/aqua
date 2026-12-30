# Aqua

Aqua is a self-hosted web platform: Go services for identity, users, content,
and administration, plus Vue 3 frontends for the public site and admin console.

> This repository contains the reusable application code plus a self-contained
> quick-start deployment under `deploy/`. The example commits demo-only
> configuration and secrets so it runs out of the box; replace them for real
> deployments. The private server toolbox is not included.

## Stack

- **Backend:** Go, Gin, gRPC, protobuf, Wire
- **Frontend:** Vue 3, TypeScript, Vite, npm workspaces
- **Infrastructure:** PostgreSQL, Redis, etcd, Meilisearch

## Repository layout

| Path | Purpose |
| --- | --- |
| `server/` | Go services (`admin`, `blog`, `iam`), shared packages, protobuf contracts, migrations |
| `frontend/` | npm workspace with `apps/admin`, `apps/blog`, `apps/passport`, and shared packages |
| `postgres/` | Database schema and an example bootstrap script |
| `deploy/` | Single-host Docker Compose deployment example |

## Quick start

### 1. Backend

Copy the example configuration and replace every placeholder:

```bash
cd server
cp ../deploy/config/app.example.yaml config/app.yaml
cp ../deploy/config/admin.example.yaml config/admin.yaml
```

Generate JWT keys for local development (see `server/config/README.md`), then
start the services you need:

```bash
go run ./services/mono/cmd -config-dir=./config
# or run one standard service process at a time:
go run ./services/iam/cmd -config-dir=./config
```

The full stack expects PostgreSQL, Redis, etcd, and Meilisearch to be reachable
at the hosts configured in `config/app.yaml`. Run the example bootstrap first,
then apply `postgres/structure/web-structure.sql`.

### 2. Frontend

```bash
cd frontend
npm install
cp .env.development.example .env.development
npm run dev:blog
# or: npm run dev:admin / npm run dev:passport
```

Build all apps with `npm run build:admin`, `npm run build:blog`, and
`npm run build:passport`.

## Deployment example

`deploy/` contains a small Docker Compose stack with PostgreSQL, Redis, etcd,
Meilisearch, the API services, and an nginx frontend. `COMPOSE_PROFILES=mono`
runs the API as one composite container; `COMPOSE_PROFILES=split` runs `iam`,
`admin`, and `blog` as separate containers. It is a starting point, not a
hardened production setup. The example also seeds demo accounts, roles,
permissions, tags, articles, the about page, and a comment on first boot. See
[deploy/README.md](./deploy/README.md) for the demo credentials and the
one-command start.

## Configuration and secrets

- Never commit real `*.pem` files, database passwords, SMTP credentials, API
  tokens, or provider keys.
- `deploy/config/*.example.yaml` and `frontend/.env*.example` are templates.
- `deploy/.env`, `deploy/config/app.yaml`, `deploy/config/admin.yaml`, and
  `deploy/secrets/` are committed demo-only values for the quick-start example.
  They are not production credentials; rotate them before exposing the stack.
- In production, mount secrets at `/run/secrets/` and keep real configuration
  outside the repository.
- The `deploy/` example deliberately excludes TLS certificates, real domains,
  and private services; supply those in your own deployment environment.

## Development checks

```bash
cd server && make check
cd frontend && npm run check
```

## License

[![License: MITNC-1.1](https://img.shields.io/badge/License-MITNC--1.1-red.svg)](https://github.com/the-shop/mitnc/blob/v1.1/LICENSE)

MITNC-1.1 (MIT + No Capture), a source-available license that is not OSI open source. See [LICENSE](./LICENSE) for the full terms.
