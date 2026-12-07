#!/usr/bin/env sh
set -eu

install -d -m 0700 -o postgres -g postgres /run/cloudcitadel-tls
install -m 0600 -o postgres -g postgres /run/secrets/server.key /run/cloudcitadel-tls/server.key
install -m 0644 -o postgres -g postgres /run/secrets/server.crt /run/cloudcitadel-tls/server.crt
if [ ! -s "$PGDATA/PG_VERSION" ]; then
  for role in migrate app; do
    install -m 0400 -o postgres -g postgres "/run/secrets/$role-password" "/run/cloudcitadel-tls/$role-password"
  done
fi
# The official entrypoint initializes storage and drops privileges before starting PostgreSQL.
exec docker-entrypoint.sh postgres "$@"
