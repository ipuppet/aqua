# Aqua quick-start deployment

This directory is a **self-contained, single-host Docker Compose example** for
Aqua. It ships with a working `.env`, runtime configuration, demo secrets, and a
PostgreSQL init script that seeds sample data, so a fresh checkout can be
started without any manual configuration step.

> **Demo-only credentials.** The files `deploy/.env`, `deploy/config/app.yaml`,
> `deploy/config/admin.yaml`, and everything under `deploy/secrets/` are
> committed on purpose so the example works out of the box. They are **not**
> production secrets. Rotate them and replace `example.com` before exposing the
> stack to the public internet.

## Quick start

You need Docker Engine with Compose v2. The frontend production build calls
`https://api.<AQUA_DOMAIN>`, so terminate TLS for the four hostnames in front of
`HTTP_PORT`:

| Hostname | Purpose |
| --- | --- |
| `admin.example.com` | admin console |
| `blog.example.com` | public blog |
| `passport.example.com` | login and registration |
| `api.example.com` | public API |

For a local trial, point those four names at `127.0.0.1` in `/etc/hosts` and
put a local TLS reverse proxy (for example Caddy or nginx) in front of
`http://127.0.0.1:8080`.

```bash
cd deploy
docker compose up -d --build
docker compose ps
```

On first boot PostgreSQL creates the `web` database, loads the schema, and runs
the sample-data seed. Then open:

- `https://admin.example.com` — admin console;
- `https://blog.example.com` — public site;
- `https://passport.example.com` — login page.

### Demo accounts

| Username | Password | Role | Permissions |
| --- | --- | --- | --- |
| `admin` | `Aqua@123456` | `admin` | `ALL`, user/RBAC/blog/file managers |
| `demo` | `Demo@123456` | `user` | default role, no admin permissions |

You can smoke-test the API without a TLS proxy by sending the hostname in the
request:

```bash
curl -s -H 'Host: api.example.com' http://127.0.0.1:8080/ping
curl -s -H 'Host: api.example.com' http://127.0.0.1:8080/v1/articles
```

### Seeded sample data

`postgres/initdb.d/10-seed.sh` runs `postgres/seed/sample-data.sql` after the
schema is created. It adds:

- the `user` (id `0`, used as the default role on registration) and `admin`
  roles, plus the `ALL`, `user.manager`, `rbac.manager`, `blog.manager`, and
  `file.manager` permissions;
- the `admin` and `demo` accounts and their role assignments;
- three sample articles, six tags, the reserved `About` article (`aid = -1`),
  and one sample comment.

The seed is idempotent: existing rows are left untouched when it is run again.

The articles are written directly to PostgreSQL, so trigger the Meilisearch
index once after first boot: log into the admin console, open **文章管理**, and
click **同步索引**. After that, the blog's search page can find the seeded
articles.

### Reset or apply the seed to an existing volume

Initialization scripts only run on a brand-new PostgreSQL data directory. To
start over (this deletes database and upload volumes):

```bash
docker compose down -v
docker compose up -d --build
```

To apply the idempotent seed to an already initialized database without
deleting it:

```bash
docker compose exec -T postgres psql -U postgres -d web -f /seed/sample-data.sql
```

## Layout

```text
deploy/
├── .env                     # committed demo domain / port / compose profile
├── .env.example
├── compose.yaml
├── config/
│   ├── app.yaml             # committed demo runtime configuration
│   ├── admin.yaml           # committed demo admin configuration
│   └── *.example.yaml       # placeholder templates
├── nginx/
│   ├── proxy.inc
│   └── templates/default.conf.template
├── postgres/
│   ├── initdb.d/00-app.sh   # create role/database and load schema
│   ├── initdb.d/10-seed.sh  # load the sample data
│   └── seed/sample-data.sql
└── secrets/                 # committed demo passwords and JWT keys
```

The frontend image is defined in `frontend/Dockerfile` and is built with the
repository root as its context.

The server image also packages `server/storage` (admin menu, table structure,
and the password-reset email template). The API volume is mounted at
`/app/server/storage/image`, and the frontend serves that same volume at
`/srv/aqua/image`.

## Configuration

`deploy/.env` selects the public domain, host port, and API topology:

```dotenv
AQUA_DOMAIN=example.com
HTTP_PORT=8080
COMPOSE_PROFILES=mono
```

If your network has trouble reaching the default Go module and npm registries,
point the build at mirrors without editing the Dockerfiles:

```bash
GOPROXY='https://goproxy.cn,https://proxy.golang.org,direct' \
NPM_REGISTRY='https://registry.npmmirror.com' \
docker compose up -d --build
```

`deploy/config/app.yaml` and `deploy/config/admin.yaml` are mounted read-only
into the API containers. Their values must match the files under
`deploy/secrets/`:

- `database.password` ↔ `secrets/postgres_app.txt`;
- `redis.password` ↔ `secrets/redis.txt`;
- `meilisearch.api_key` ↔ `secrets/meili.txt`;
- the JWT files are mounted at `/run/secrets/web_jwt_private` and
  `/run/secrets/web_jwt_public`.
- `auth.passport_url` is the public Passport origin used by password-reset
  email links; `auth.cookie_domain` scopes cross-subdomain login cookies.

The files in `secrets/` are plain-text demo secrets. When rotating them, update
the matching config values in the same change. The `.example.yaml` and
`.env.example` files remain placeholders for your own deployment.

## API deployment topologies

The Compose file defines both topologies and selects one through
`COMPOSE_PROFILES`:

- `mono` (the committed `.env` value): the composite `mono` container runs
  `iam`, `admin`, and `blog` in one process. It publishes the `iam`, `admin`,
  and `blog` network aliases so the nginx upstream names resolve to it.
- `split`: one container per service (`iam`, `admin`, `blog`), each built from
  its own `cmd` entry point.

In both topologies nginx routes every `/v1/...` request by resource root to the
service that owns it, and the public URLs are identical. `mono` is the
transition host; new deployment work targets the split topology first.

TLS is terminated outside this Compose stack. The bundled nginx only listens on
HTTP (`HTTP_PORT`).

## Updating

```bash
git pull
cd deploy
docker compose up -d --build
```

Named volumes keep database and uploaded images across rebuilds. Rebuilding
does not re-run init scripts; see the seed/reset commands above if you need to
reapply sample data.

## Production notes

- This is an example, not a hardened production deployment.
- Rotate every committed demo secret and replace the demo accounts.
- Restrict the API CORS policy to your real frontend origins; the example
  reflects any origin because cookie authentication is shared across the four
  subdomains.
- Replace the image tags with versions you have tested.
- Back up `postgres_data` and `storage_data`.
- `deploy/nginx/templates/default.conf.template` owns the `/v1/...` resource-to-upstream
  map. Changing route ownership requires updating that map together with the
  service annotations; `server/scripts/checks/check_api_paths.sh` enforces parity.
