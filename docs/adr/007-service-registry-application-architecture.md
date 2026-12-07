# ADR-007 — Service Registry Application Architecture

**Accepted** · Recorded 2026-12-02 · M2 — Go REST API and local application testing

## Context
CloudCitadel requires a realistic application workload to validate its private-by-default AWS architecture in subsequent milestones.

The application must support HTTP communication, persistent storage, containerization, automated testing, health monitoring and future cloud infrastructure integration.

M2 must remain entirely local, without AWS resource provisioning or cloud expenditure.

The application shall demonstrate sound software engineering practices without unnecessary architectural complexity.

## Application scope

Implement a centralized Service Registry for registering, retrieving, listing, filtering, updating and deleting software service metadata.

The application is a service catalog. Automatic service discovery and real-time monitoring are out of scope.

## Architectural decision

[ADR-008](008-application-port-revision.md) supersedes only the original application port below. The active application port is TCP 18080.

Implement a layered monolith using Go and PostgreSQL.

The application shall remain a single deployable unit with three logical layers:

- HTTP layer: routing, request decoding, response serialization and HTTP error mapping.
- Service layer: business logic and domain validation.
- Repository layer: PostgreSQL queries and data persistence.

Dependencies shall follow HTTP → Service → Repository.

Use:

- Go standard library `net/http`.
- PostgreSQL.
- `pgx` with connection pooling.
- Explicit dependency injection without external frameworks.
- Versioned SQL migrations.
- Parameterized SQL queries.

External HTTP frameworks, ORMs, microservices and unnecessary abstraction layers are excluded.

The application shall use TCP port 8080, consistent with the approved M1 network design. PostgreSQL shall use TCP port 5432.

## Data model

Use a single PostgreSQL table named `services`.

| Column | Type | Constraints |
|---|---|---|
| id | UUID | Primary key |
| name | VARCHAR(100) | NOT NULL |
| description | TEXT | Optional |
| version | VARCHAR(50) | NOT NULL |
| environment | VARCHAR(20) | NOT NULL |
| status | VARCHAR(20) | NOT NULL |
| owner | VARCHAR(100) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Enforce a composite uniqueness constraint on `(name, environment)`.

## Business rules

- Service names shall follow lowercase kebab-case.
- Service names shall be unique within each environment.
- Supported environments are `development`, `staging`, and `production`.
- Supported statuses are `active` and `inactive`.
- Status represents administrative state. Runtime health is handled separately by the health endpoints.
- Name, version, environment, status and owner are required.
- Service identifiers shall be immutable.
- Creation and update timestamps shall be managed internally.
- Deletion shall permanently remove the database record.
- Applicable integrity rules shall be enforced through database constraints.

## REST API contract

Expose a versioned REST API using JSON.

| Method | Endpoint | Success status |
|---|---|---|
| POST | /api/v1/services | 201 Created |
| GET | /api/v1/services | 200 OK |
| GET | /api/v1/services/{id} | 200 OK |
| PATCH | /api/v1/services/{id} | 200 OK |
| DELETE | /api/v1/services/{id} | 204 No Content |
| GET | /healthz | 200 OK |
| GET | /readyz | 200 OK |

The API shall support:

- CRUD operations.
- Filtering by service metadata.
- Limit-and-offset pagination with bounded result sizes.
- Input validation.
- Consistent JSON error responses.

Missing resources shall return HTTP 404.

Uniqueness violations shall return HTTP 409.

Invalid requests shall receive appropriate client error responses.

Internal errors shall not expose sensitive implementation details.

## Health and readiness

- `/healthz` shall indicate application liveness independently of PostgreSQL availability.
- `/readyz` shall indicate readiness to serve database-dependent requests.
- Readiness failures shall return HTTP 503.
- Database connectivity checks shall use bounded execution time.

## Local execution

[ADR-009](009-local-container-security-boundary.md) specifies how explicit container mode, Compose publishing, and local PostgreSQL TLS implement this boundary.

Docker Compose shall provide a reproducible local application and PostgreSQL environment.

- Configuration shall be supplied through environment variables.
- Credentials shall not be committed to source control.
- The application shall be containerized.
- Host-side application port publishing shall be restricted to the loopback interface.
- PostgreSQL shall communicate with the application through the local container network.
- PostgreSQL shall not require a published host port for normal application execution.

## Testing strategy

| Category | Technology | Responsibility |
|---|---|---|
| Unit testing | Go testing, Testify | Business rules and input validation |
| HTTP testing | httptest | HTTP contract, requests and responses |
| Integration testing | Testcontainers | PostgreSQL, migrations and persistence |
| Smoke testing | Docker Compose | Local application functionality |
| Security scanning | Trivy | Container image vulnerabilities |

Integration tests shall use disposable PostgreSQL instances rather than shared or production databases.

Test results and security findings shall remain visible and documented.

## Security boundary

M2 is exclusively intended for local development and testing.

Authentication and authorization are outside the scope of M2 but must be addressed before public API exposure.

Localhost restrictions are not a substitute for application-level authentication or authorization.

Database credentials, sensitive configuration and internal implementation errors shall not be exposed through API responses.

No AWS credentials, service APIs or paid AWS services are required during M2.

## Alternatives considered

| Alternative | Decision | Rationale |
|---|---|---|
| Microservices | Rejected | Unnecessary operational complexity |
| External HTTP framework | Rejected | Standard library satisfies current requirements |
| ORM | Rejected | Explicit SQL provides sufficient control and transparency |
| Extended service lifecycle | Deferred | Two statuses satisfy current requirements |
| Soft deletion | Rejected | Historical record retention is not required |
| Cursor-based pagination | Deferred | Limit and offset are sufficient for the initial workload |
| Unbounded listing | Rejected | Response sizes must be bounded |
| Public API exposure | Deferred | Authentication and authorization are not implemented |

## Consequences

### Benefits

- Clear separation of responsibilities.
- Reduced operational complexity.
- Independent testing of business logic and persistence.
- Predictable naming and data integrity.
- Reproducible local development.
- Compatibility with future CloudCitadel infrastructure.
- No cloud expenditure during M2.

### Accepted limitations

- Application components cannot be deployed independently.
- PostgreSQL is required for full application functionality.
- Hard deletion does not preserve historical service records.
- Offset pagination may become inefficient at large data volumes.
- Authentication and authorization remain future requirements.
- Local testing does not validate AWS runtime behavior.

## M1 preservation

Preserve the approved Network Foundation and ADR-001 through ADR-006.

The [M1 closeout](../milestones/M1.md#final-local-validation) records the historical baseline.

- 26 Terraform-managed items.
- AWS provider 6.74.0.
- 13 passing mocked Terraform tests.
- 3 passing companion checks.
- 48 passing Checkov checks.
- 4 approved deferred Checkov findings.
- 0 skipped checks.
- 0 parsing errors.

Preserve the following approved deferrals:

| Finding | Description | Target milestone |
|---|---|---|
| CKV2_AWS_5 | ALB security group attachment | M3 |
| CKV2_AWS_5 | Application security group attachment | M3 |
| CKV2_AWS_5 | PostgreSQL security group attachment | M4 |
| CKV2_AWS_11 | VPC Flow Logs | M7 |

Do not resolve, suppress or reclassify these findings during M2.

Existing limitations concerning live AWS validation shall remain documented.

## Out of scope

- Frontend application.
- Automatic service discovery.
- Distributed microservices.
- Kubernetes deployment.
- AWS resource provisioning.
- Terraform infrastructure extensions.
- Real-time service monitoring.
- Event-driven communication.
- Authentication and authorization implementation.
- Historical records and soft deletion.
- Distributed caching.

## Validation criteria

These criteria apply to a future implementation. The [M2.0 closeout](../milestones/M2.0.md) records baseline inspection only.

- Confirm a single deployable application with dependencies flowing from HTTP through Service to Repository, using the approved libraries and parameterized SQL.
- Verify CRUD success statuses, missing-resource and conflict responses, and the agreed filters, pagination, and JSON errors with HTTP tests.
- Test input validation, environment-scoped name uniqueness, immutable IDs, internally managed timestamps, and permanent deletion.
- Apply versioned migrations to disposable PostgreSQL and verify database constraints, persistence through the API, and database failure behavior. This supports F2 in the [architecture requirements](../architecture/requirements.md).
- Verify liveness remains available when PostgreSQL is down and readiness returns 503 within a bounded time.
- Smoke-test Docker Compose, loopback-only application publishing, and database access on the container network without a published PostgreSQL port.
- Scan the container image with Trivy and document findings against the threshold agreed before implementation validation.
- Confirm the M1 configuration, lock file, and approved deferrals remain preserved. See the [M1 closeout](../milestones/M1.md) and [M1.8 deferrals](../milestones/M1.8.md#approved-deferrals).

## Approved technical specifications

The human owner approved the [M2 technical specification](../milestones/M2-technical-specification.md) on 2026-12-02. It records the toolchain and database versions, migration strategy, pagination and filters, error schema, UUID generation, and final coverage and Trivy gates. Implementation and validation remain phased under the applicable milestone authorizations.

## Engineering governance

CloudCitadel follows a human-directed, AI-assisted engineering methodology.

Architectural decisions require explicit human approval. Implementation must remain within the approved milestone scope. Deviations require human review.

Source code and documentation shall be written in English.

No commits, pushes or AWS provisioning shall occur without explicit human authorization.

Project expenditure shall remain EUR 0.

## Acceptance

ADR-007 architectural decisions have been approved by the human owner.

Implementation authorization, implementation validation and milestone completion remain separate approval gates.
