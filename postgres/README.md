# PostgreSQL

- `structure/web-structure.sql` is the hand-maintained Aqua schema. Load it
  into a fresh database as a database owner or superuser; the script creates
  the `blog` and `ums` schemas and objects owned by the `web` application role.
- `initdb.d/0-init.sql.example` is a minimal bootstrap script that creates the
  `web` role and database. Copy it to `0-init.sql` and replace the password
  placeholder before using it.

For a manual setup, run the bootstrap first, then load the schema:

```bash
psql -v ON_ERROR_STOP=1 -U postgres -f initdb.d/0-init.sql
psql -v ON_ERROR_STOP=1 -U postgres -d web -f structure/web-structure.sql
```

See `deploy/README.md` for a Docker Compose example that creates the role and
loads `structure/web-structure.sql` automatically on first boot.
