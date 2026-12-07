#!/usr/bin/env bash
set -euo pipefail

target=${CLOUDCITADEL_LOCAL_SECRETS:-.cloudcitadel-local}
files=(ca.key ca.crt server.key server.crt bootstrap-password migrate-password app-password migrate-url app-url)
if [[ -d "$target" ]]; then
  for file in "${files[@]}"; do
    if [[ ! -s "$target/$file" ]]; then
      printf 'Incomplete secret directory. Restore the original material or choose a fresh directory.\n' >&2
      exit 1
    fi
  done
  printf 'Existing local credentials and certificates preserved.\n'
  exit 0
fi

umask 077
mkdir -- "$target"
trap 'if [[ $ready != yes ]]; then rm -f -- "${files[@]/#/$target/}" "$target/server.csr" "$target/ca.srl"; rmdir -- "$target"; fi' EXIT
ready=no
openssl req -x509 -newkey ec:<(openssl ecparam -name prime256v1) -noenc \
  -keyout "$target/ca.key" -out "$target/ca.crt" -days 365 -subj '/CN=CloudCitadel local CA' \
  -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign'
openssl req -new -newkey ec:<(openssl ecparam -name prime256v1) -noenc \
  -keyout "$target/server.key" -out "$target/server.csr" -subj '/CN=db'
openssl x509 -req -in "$target/server.csr" -CA "$target/ca.crt" -CAkey "$target/ca.key" \
  -CAcreateserial -out "$target/server.crt" -days 90 -extfile <(printf '%s\n' \
  'subjectAltName=DNS:db' 'basicConstraints=critical,CA:FALSE' 'extendedKeyUsage=serverAuth')
rm -- "$target/server.csr" "$target/ca.srl"
for role in bootstrap migrate app; do
  openssl rand -hex 32 > "$target/$role-password"
done
for role in migrate app; do
  password=$(<"$target/$role-password")
  printf 'postgresql://registry_%s:%s@db:5432/registry?sslmode=verify-full&sslrootcert=/run/secrets/ca.crt\n' \
    "$role" "$password" > "$target/$role-url"
done
unset password
# Compose file secrets retain host permissions. The parent stays mode 0700,
# while each isolated non-root client mount must be readable by its container user.
chmod 0444 "$target/ca.crt" "$target/migrate-url" "$target/app-url"
chmod 0600 "$target/ca.key" "$target/server.key"
ready=yes
printf 'Created local credentials and TLS material.\n'
