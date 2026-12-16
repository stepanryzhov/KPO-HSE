#!/bin/sh
set -eu

attempt=0
until PGCONNECT_TIMEOUT=2 psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 -c 'SELECT 1' >/dev/null 2>&1; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 30 ]; then
        echo 'PostgreSQL не готов к миграциям после 30 попыток' >&2
        exit 1
    fi
    sleep 1
done

psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 \
    -c 'CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)'

for file in /migrations/*.sql; do
    psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 --single-transaction \
        -v migration="${file##*/}" -v file="$file" -f - <<'SQL'
LOCK TABLE schema_migrations IN EXCLUSIVE MODE;
SELECT NOT EXISTS (SELECT 1 FROM schema_migrations WHERE name = :'migration') AS pending \gset
\if :pending
    \echo Applying :migration to :DBNAME
    \i :file
    INSERT INTO schema_migrations (name) VALUES (:'migration');
\endif
SQL
done

exec "$@"
