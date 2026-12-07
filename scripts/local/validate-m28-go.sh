#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
source "$root/scripts/local/validation-exit.sh"
export GOTOOLCHAIN=go1.27.4 GOWORK=off TESTCONTAINERS_HOST_OVERRIDE=127.0.0.1
export GOTELEMETRY=off
umask 077
evidence=$(mktemp -d)
printf 'M2.8 Go evidence: %s\n' "$evidence"
export GOCACHE=${GOCACHE:-"$evidence/cache"}
export CLOUDCITADEL_SUBPROCESS_COVER="$evidence/subprocess"
mkdir "$CLOUDCITADEL_SUBPROCESS_COVER"

snapshot() {
    docker ps -a --format '{{.ID}} {{.Names}}' | sort &&
    docker network ls --format '{{.ID}} {{.Name}}' | sort &&
    docker volume ls -q | sort
}

cleanup() {
    local listeners
    for _ in {1..20}; do
        snapshot > "$evidence/docker-after" || return
        listeners=$(ss -H -ltn 'sport = :18080') || return
        if cmp -s "$evidence/docker-before" "$evidence/docker-after" && [[ -z "$listeners" ]]; then
            printf 'Docker inventories match; no API listener remains.\n'
            return 0
        fi
        sleep 1 || return
    done
    diff -u "$evidence/docker-before" "$evidence/docker-after"
    return 1
}

source_state() {
    find cmd internal -type f -name '*.go' -print0 | sort -z | xargs -0 sha256sum
}

validate() {
    cd "$root/app"
    test "$(go version)" = 'go version go1.27.4 linux/amd64'
    test "$(GOTOOLCHAIN=local go version)" = 'go version go1.22.2 linux/amd64'
    test "$(go env CGO_ENABLED)" = 1
    go mod verify
    local go_root formatting
    go_root=$(go env GOROOT)
    formatting=$("$go_root/bin/gofmt" -l cmd internal)
    test -z "$formatting"
    go build ./...
    go vet ./...
    go vet -tags=integration ./...
    go list ./... > "$evidence/packages"
    source_state > "$evidence/source-before"
    go test -count=1 -json -covermode=atomic -coverpkg=./... -coverprofile="$evidence/unit.cover" ./... > "$evidence/unit.json"
    CLOUDCITADEL_SUBPROCESS_MODE=coverage go test -tags=integration -count=1 -json -covermode=atomic -coverpkg=./... -coverprofile="$evidence/integration.cover" ./... > "$evidence/integration.json"
    go test -race -count=1 -json ./... > "$evidence/unit-race.json"
    CLOUDCITADEL_SUBPROCESS_MODE=race go test -tags=integration -race -count=1 -json ./... > "$evidence/integration-race.json"
    source_state > "$evidence/source-after"
    cmp "$evidence/source-before" "$evidence/source-after"
    for dir in "$CLOUDCITADEL_SUBPROCESS_COVER"/*; do
        go tool covdata textfmt -i="$dir" -o="$dir.cover"
    done
    python3 "$root/scripts/local/merge-coverage.py" "$evidence/packages" "$evidence/unified.cover" \
        "$evidence/unit.cover" "$evidence/integration.cover" "$CLOUDCITADEL_SUBPROCESS_COVER"/*.cover | tee "$evidence/coverage.tsv"
    go tool cover -func="$evidence/unified.cover" > "$evidence/functions.txt"
}

listeners=$(ss -H -ltn 'sport = :18080')
test -z "$listeners"
snapshot > "$evidence/docker-before"
with_cleanup cleanup validate
