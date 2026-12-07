#!/usr/bin/env sh
set -eu

# Runs only on an empty data volume through the official PostgreSQL initialization path.
# Root-only source files are staged for this script by the entrypoint.
MIGRATE_PASSWORD=$(cat /run/cloudcitadel-tls/migrate-password)
APP_PASSWORD=$(cat /run/cloudcitadel-tls/app-password)
export MIGRATE_PASSWORD APP_PASSWORD
psql --no-psqlrc --set ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
\getenv migrate_password MIGRATE_PASSWORD
\getenv app_password APP_PASSWORD
CREATE ROLE registry_migrate LOGIN PASSWORD :'migrate_password';
CREATE ROLE registry_app LOGIN PASSWORD :'app_password';
REVOKE ALL ON DATABASE registry FROM PUBLIC;
GRANT CONNECT ON DATABASE registry TO registry_migrate, registry_app;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
ALTER SCHEMA public OWNER TO registry_migrate;
GRANT USAGE ON SCHEMA public TO registry_app;
SQL
rm -- /run/cloudcitadel-tls/migrate-password /run/cloudcitadel-tls/app-password
