# Aqua quick-start deployment

This directory is a **self-contained, single-host Docker Compose example** for
Aqua. It ships with a working `.env`, runtime configuration, demo secrets, and a
PostgreSQL init script that seeds sample data, so a fresh checkout can be
started without any manual configuration step.

> **Demo-only credentials.** The files `deploy/.env`, `deploy/config/app.yaml`,
> `deploy/config/admin.yaml`, and everything under `deploy/secrets/` are
> committed on purpose so the example works out of the box. They are **not**
> production secrets. Rotate them before exposing the stack to the public
> internet.

## Quick start

You need Docker Engine with Compose v2. No domain, DNS entries, `/etc/hosts`
edits, or TLS reverse proxy are required: the bundled nginx publishes the API
and the three frontends on separate ports of the same host.

| Port (default) | Purpose |
| --- | --- |
| `8080` | public API (`/v1/...`, `/image/...`) |
| `8081` | admin console |
| `8082` | public blog |
| `8083` | login and registration (Passport) |

```bash
cd deploy
docker compose up -d --build
docker compose ps
```

On first boot PostgreSQL creates the `web` database, loads the schema, and runs
the sample-data seed. Then open:

- `http://localhost:8081` — admin console;
- `http://localhost:8082` — public site;
- `http://localhost:8083` — login page.

When the browser runs on a different machine, replace `localhost` with the
host's IP or hostname in `VITE_API`, `VITE_PASSPORT_URL`, and
`deploy/config/*.yaml`, then rebuild:

```bash
docker compose up -d --build
```

### Demo accounts

| Username | Password | Role | Permissions |
| --- | --- | --- | --- |
| `admin` | `Aqua@123456` | `admin` | `ALL`, user/RBAC/blog/file managers |
| `demo` | `Demo@123456` | `user` | default role, no admin permissions |

You can smoke-test the API directly:

```bash
curl -s http://127.0.0.1:8080/ping
curl -s http://127.0.0.1:8080/v1/articles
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
├── .env                     # committed demo API address / ports / compose profile
├── .env.example
├── compose.yaml
├── frontend.Dockerfile      # frontend image (context: repository root)
├── server.Dockerfile        # API image (context: repository root)
├── config/
│   ├── app.yaml             # committed demo runtime configuration
│   ├── admin.yaml           # committed demo admin configuration
│   └── *.example.yaml       # placeholder templates
├── nginx/
│   ├── default.conf         # per-port server blocks + /v1/ upstream map
│   └── proxy.inc
├── postgres/
│   ├── initdb.d/00-app.sh   # create role/database and load schema
│   ├── initdb.d/10-seed.sh  # load the sample data
│   └── seed/sample-data.sql
└── secrets/                 # committed demo passwords and JWT keys
```

The image definitions live in `deploy/`, and both are built with the
repository root as their context (filtered by the root `.dockerignore`).

Static assets (admin menu, table structure, and the password-reset email
template) are embedded into the server binary via `go:embed`. Uploaded images
live on a separate volume mounted at `/app/image`, and the frontend serves that
same volume at `/srv/aqua/image`.

## Configuration

`deploy/.env` selects the API address, the four host ports, and the API
topology:

```dotenv
VITE_API=http://localhost:8080
VITE_PASSPORT_URL=http://localhost:8083
VITE_COOKIE_DOMAIN=
API_PORT=8080
ADMIN_PORT=8081
BLOG_PORT=8082
PASSPORT_PORT=8083
COMPOSE_PROFILES=mono
```

- `VITE_API` is the full API base URL baked into the frontend build. It is used
  as-is (only trailing slashes are trimmed); no scheme, subdomain, or port is
  derived from it. An empty value means same-origin.
- `VITE_PASSPORT_URL` is the Passport origin used by the admin console when
  redirecting to login. Set it explicitly in multi-port deployments; an empty
  value falls back to the admin console's own origin (only correct when a
  single-origin gateway serves all apps).
- `VITE_COOKIE_DOMAIN` is optional. Leave it empty for host-only cookies,
  which browsers share across every port on the same host; set a parent domain
  only when splitting frontends across subdomains.

`deploy/config/app.yaml` and `deploy/config/admin.yaml` are mounted read-only
into the API containers. Their values must match the files under
`deploy/secrets/`:

- `database.password` ↔ `secrets/postgres_app.txt`;
- `redis.password` ↔ `secrets/redis.txt`;
- `meilisearch.api_key` ↔ `secrets/meili.txt`;
- the JWT files are mounted at `/run/secrets/web_jwt_private` and
  `/run/secrets/web_jwt_public`.
- `auth.passport_url` is the public Passport origin used by password-reset
  email links; keep it in sync with `VITE_PASSPORT_URL`.
- `file.url_prefix` in `admin.yaml` is the public URL prefix for uploaded
  images; point it at `VITE_API` + `/image`.
- `auth.cookie_domain` scopes the HttpOnly refresh cookie; leave empty for
  host-only cookies.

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

The bundled nginx listens on HTTP only. If you terminate TLS in front of it,
forward `X-Forwarded-Proto: https` so the API issues `Secure` cookies. The
bundled nginx accepts only an explicit `https` value from that header and
ignores any other client-supplied value (falling back to `$scheme`).

Cookie `Secure` policy (frontend and API agree):

- HTTPS, direct TLS, or `X-Forwarded-Proto: https` → cookies are `Secure`.
- Plain HTTP on loopback or private networks (`localhost`, `127.0.0.0/8`,
  `10/8`, `172.16/12`, `192.168/16`, link-local) → cookies are not `Secure`
  so the local/LAN HTTP demo can log in. Use TLS for anything beyond a
  trusted network.
- Plain HTTP on a public hostname → cookies stay `Secure` (fail closed), so
  a proxy that forgets `X-Forwarded-Proto` cannot silently downgrade them.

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
  reflects any origin so cookie authentication works across the four ports.
- Replace the image tags with versions you have tested.
- Back up `postgres_data` and `storage_data`.
- Terminate TLS in front of nginx for any non-local deployment and forward
  `X-Forwarded-Proto: https`; the default port-based HTTP setup sends auth
  cookies without `Secure` over the local network.
- `deploy/nginx/default.conf` owns the `/v1/...` resource-to-upstream map.
  Changing route ownership requires updating that map together with the
  service annotations; `server/scripts/checks/check_api_paths.sh` enforces parity.
