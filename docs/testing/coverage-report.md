# M2.8 unified Go coverage

Go 1.27.4 measured all nine first-party packages using atomic statement coverage. Every package in `go list ./...` contributed executable statements. The domain package's one executable statement is in the denominator even though it was untested. External dependencies contribute no statements and no first-party package was excluded.

| Package | Covered statements | Eligible statements | Coverage |
| --- | ---: | ---: | ---: |
| `cmd/api` | 29 | 39 | 74.3590% |
| `cmd/healthprobe` | 5 | 7 | 71.4286% |
| `cmd/migrate` | 21 | 34 | 61.7647% |
| `internal/config` | 75 | 78 | 96.1538% |
| `internal/domain` | 0 | 1 | 0% |
| `internal/handler` | 156 | 162 | **96.2963%** |
| `internal/migration` | 24 | 32 | 75.0000% |
| `internal/repository` | 58 | 68 | **85.2941%** |
| `internal/service` | 45 | 47 | **95.7447%** |
| **Overall** | **413** | **468** | **88.2479%** |

The handler, repository, service, and overall gates passed their 85%, 80%, 90%, and 80% thresholds, respectively. The wrapper compares the exact integer counts against the thresholds.

## Collection and reconciliation

Run `bash scripts/local/validate-m28-go.sh` from the repository root with Docker access, a free loopback TCP 18080, Go 1.27.4, Python 3, and `ss`. The script reports its temporary evidence directory. It captures the before and after inventories, static checks, JSON test events, and source hashes. It runs these four test commands from `app/`.

```bash
go test -count=1 -json -covermode=atomic -coverpkg=./... -coverprofile="$evidence/unit.cover" ./...
CLOUDCITADEL_SUBPROCESS_MODE=coverage go test -tags=integration -count=1 -json -covermode=atomic -coverpkg=./... -coverprofile="$evidence/integration.cover" ./...
go test -race -count=1 -json ./...
CLOUDCITADEL_SUBPROCESS_MODE=race go test -tags=integration -race -count=1 -json ./...
```

The coverage run builds the API, migration command, and health probe with `go build -cover -covermode=atomic -coverpkg=./...`. Each process gets a unique `GOCOVERDIR`. The test checks that each process emits metadata and counter files, including the two expected migration failures. The final run produced nine usable directories across two API, two health-probe, three successful migration and two intentionally failing migration executions. Separate race builds use `go build -race`. The test observes subprocess output and exit statuses. Production runtime images are outside those instrumentation runs.

`go tool covdata textfmt` converts each native subprocess dataset. The merger checks atomic mode, package membership, statement counts, and matching per-file block layouts. It unions source spans and uses a nonzero hit from any run to mark the span covered. Each span contributes its statement count once. The result is a Go text profile verified with `go tool cover -func`. Source hash snapshots matched before and after collection. The final measurements are separate from M2.6 and M2.7 historical percentages.

## Wrapper status investigation

The historical M2.6 transcript shows a completed Go coverage test, successful cleanup text, and outer wrapper exit 1. The original process-level status trace is unavailable, so the exact historical cause remains unresolved.

The replacement invokes cleanup on exit, reports a cleanup failure independently, preserves a primary failure status when both steps fail, and returns a cleanup failure when validation succeeds. `bash scripts/local/test-validation-exit.sh` verified this with a real intentionally failing Go test, an incompatible coverage profile, and cleanup fixtures. The observed statuses were 0 for success, 1 for the failing Go test, 1 for incompatible coverage, 9 for cleanup failure alone, and 7 when both primary and cleanup failed. Cleanup ran on all five paths. An initial fixture bug was caused by shell dynamic scoping of a shared variable name. Renaming the fixture variable made cleanup failure observable. These results validate the new wrapper. [Milestone acceptance](../milestones/M2.8.md)

## R1 acceptance note

The owner approved an amendment to M2.8 criterion 2 on 2026-12-03. The replacement wrapper's verified reliability satisfies the revised criterion. The historical M2.6 exit 1 remains unexplained. [Approved amendment](../milestones/M2.8.md#r1-acceptance-amendment)
