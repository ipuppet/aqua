#!/bin/sh
set -eu

: "${POSTGRES_USER:?POSTGRES_USER is required}"

# 00-app.sh has already created the web database and loaded the schema.
psql -v ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname web \
  --file /seed/sample-data.sql
