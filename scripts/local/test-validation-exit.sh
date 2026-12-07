#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")" && pwd)
source "$root/validation-exit.sh"
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
export GOTOOLCHAIN=go1.27.4 GOWORK=off
printf 'module fixture\n\ngo 1.27.4\n' > "$work/go.mod"
printf 'package fixture\nimport "testing"\nfunc TestIntentional(t *testing.T) { t.Fatal("controlled failure") }\n' > "$work/fixture_test.go"
printf 'mode: set\n' > "$work/incompatible.cover"
printf 'fixture\n' > "$work/packages"

cleanup_fixture() { printf 'ran\n' > "$work/cleanup"; return "$fixture_cleanup_status"; }
run_fixture() {
    local expected=$1 fixture_cleanup_status=$2 status=0
    shift 2
    rm -f -- "$work/cleanup"
    # Run the wrapper in a child Bash so status capture does not disable errexit inside it.
    export -f with_cleanup cleanup_fixture
    export fixture_cleanup_status work
    bash -c 'with_cleanup cleanup_fixture "$@"' bash "$@" || status=$?
    test "$status" -eq "$expected"
    test -s "$work/cleanup"
    printf 'Observed exit %d and cleanup ran.\n' "$status"
}
run_fixture 0 0 :
run_fixture 1 0 go -C "$work" test ./...
run_fixture 1 0 python3 "$root/merge-coverage.py" "$work/packages" "$work/out" "$work/incompatible.cover"
run_fixture 9 9 :
run_fixture 7 9 bash -c 'exit 7'
