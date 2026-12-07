# M2 — Service Registry technical specification

**Approved** · 2026-12-02

This specification records the implementation decisions for [ADR-007](../adr/007-service-registry-application-architecture.md). Go 1.27.4 supersedes the earlier Go 1.27.3 selection. Later-phase dependencies and images require compatibility verification during their respective implementation phases.

## Technology
- Go 1.27.4.
- PostgreSQL 18.7.
- Go standard library `net/http`.
- PostgreSQL access through `pgx` with connection pooling.
- `golang-migrate/v4` for versioned SQL migrations.
- PostgreSQL `gen_random_uuid()` for UUID generation.
- Structured logging through `log/slog`.
- Go testing, Testify, httptest and Testcontainers.
- Docker Compose for local execution.
- Trivy for container vulnerability scanning.

Verify dependency and image compatibility before their respective implementation phases. Do not install future-phase dependencies during M2.4.

## Application contract

- Layered monolith: HTTP → Service → Repository.
- Single deployable application.
- Lowercase kebab-case service names.
- Composite uniqueness on `(name, environment)`.
- Supported environments: development, staging and production.
- Supported statuses: active and inactive.
- Hard deletion.
- Immutable service identifiers.
- Internally managed timestamps.

## Pagination and filtering

- Default limit: 20.
- Maximum limit: 100.
- Minimum limit: 1.
- Default offset: 0.
- Offset must be a non-negative integer.
- Deterministic ordering: `created_at DESC, id DESC`.
- Pagination response includes items, limit, offset and total.
- Exact-match filters: name, environment, status and owner.
- Combined filters use logical AND.
- Invalid pagination and filter parameters return HTTP 400.

## Error contract

Use consistent JSON errors containing:

- `error.code`
- `error.message`
- Optional `error.details`, containing field and message entries.

Approved error mapping:

| HTTP status | Error code |
|---|---|
| 400 | VALIDATION_ERROR |
| 404 | SERVICE_NOT_FOUND |
| 405 | METHOD_NOT_ALLOWED |
| 409 | SERVICE_ALREADY_EXISTS |
| 413 | PAYLOAD_TOO_LARGE |
| 415 | UNSUPPORTED_MEDIA_TYPE |
| 500 | INTERNAL_ERROR |
| 503 | SERVICE_UNAVAILABLE |

Internal errors must not expose sensitive implementation details.

## Runtime configuration

[ADR-008](../adr/008-application-port-revision.md) supersedes the original application port. Future application container and ALB target group configuration use TCP 18080.

| Setting | Approved value |
|---|---|
| Local listen address | 127.0.0.1:18080 |
| Application port | 18080 |
| PostgreSQL port | 5432 |
| Read header timeout | 5 seconds |
| Read timeout | 10 seconds |
| Write timeout | 10 seconds |
| Idle timeout | 60 seconds |
| Graceful shutdown timeout | 10 seconds |
| Maximum request body | 1 MiB |
| Database operation timeout | 3 seconds |
| Readiness timeout | 2 seconds |

Reject unknown JSON fields and trailing JSON content when request-body decoding is introduced.

Database timeouts become applicable in M2.5. Request-body controls become applicable when body-consuming endpoints are implemented.

## Local execution and security

[ADR-009](../adr/009-local-container-security-boundary.md) specifies explicit container mode, Compose loopback publishing, verified local PostgreSQL TLS, and separated database roles. Native execution remains the default.

- Host-side application access restricted to loopback.
- No published PostgreSQL host port during normal Docker Compose execution.
- Non-root application container.
- Parameterized SQL queries.
- No committed credentials.
- No public API exposure before authentication and authorization are addressed.
- No AWS resources during M2.
- Project expenditure: EUR 0.

## Migration strategy

- Execute migrations separately from API startup.
- Start the API only after successful migrations in Docker Compose.
- Reuse the same SQL migration files for local execution and integration testing.
- Do not maintain a separate artificial test schema.

## Final M2 testing and security gates

| Metric | Required target |
|---|---|
| Service layer coverage | At least 90% |
| HTTP handler coverage | At least 85% |
| Repository layer coverage | At least 80% |
| Overall application coverage | At least 80% |
| Critical business scenarios | All passing |
| Integration tests | All passing |
| Race detector | No detected races |
| Go vet | No reported issues |

Final coverage includes integration tests. Any exclusions must be documented and justified.

Trivy policy:

- CRITICAL: blocking.
- HIGH: blocking.
- MEDIUM: report.
- LOW: report.
- UNKNOWN: report and review.

All findings must remain visible, including vulnerabilities without available fixes.

Exceptions require explicit human approval.

These final coverage and container security gates apply in M2.8.
