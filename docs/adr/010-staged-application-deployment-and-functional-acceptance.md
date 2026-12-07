# ADR-010 — Staged Application Deployment and Functional Acceptance

**Accepted** · Approved 2026-12-07 · M3.0

## Context

M3 establishes private application deployment infrastructure. M4 supplies private PostgreSQL and can demonstrate that the deployed Service Registry is ready to serve database-dependent requests. The current API validates its database configuration before opening a listener. With valid configuration it can listen during a database outage, and readiness reflects database connectivity. The owner approved deferring integrated acceptance to M4 under D3 and retaining closed ALB ingress under D4. [M3.0 owner decisions](../milestones/M3.0.md#owner-decisions-and-authorization)

## Options considered

- Stage infrastructure validation in M3 and accept integrated function in M4. This preserves startup and health semantics and supports an independently reviewable infrastructure change.
- Defer all application deployment infrastructure work until M4. This couples private placement, network policy, and deployment design review to database delivery.
- Introduce a database-free startup mode or substitute a successful liveness response for readiness. This changes the application contract or conflates liveness with database-dependent service availability.

## Decision

Use staged validation. M3 design and local implementation may proceed while M2.8 remains open. M3 local acceptance concerns infrastructure configuration and reproducible local validation. Verify private subnet placement, internal ALB configuration, TCP 18080 targeting, intended `sg-alb` and `sg-app` attachments, exclusion of the default SG, closed listener ingress, and explicitly scoped connectivity. Record actual tools, inputs, assertions, and results. Local validation establishes configuration behavior only. Any live attachment or reachability evidence requires separate AWS authorization covering architecture, cost, and cleanup. An ALB access path requires explicit authorization. This decision leaves compute selection to M3 design review. [Network security strategy](005-network-security-strategy.md#decision) · [M3 and M4 security acceptance](../architecture/requirements.md#milestone-security-acceptance-criteria)

M4 integrated acceptance requires deployed private PostgreSQL, verified CA and hostname TLS, role and secret provisioning, successful separate migrations, and evidence through an authorized access path. Verify readiness, CRUD and persistence, failure and recovery, and graceful shutdown. Verify database SG attachment and exclusion of the default SG in an authorized environment. The existing M2.8 acceptance criteria and human security review remain in force. [M2.8 owner decision](../milestones/M2.8.md#human-decision-and-current-status--2026-12-03)

## Preserved runtime contracts

- The application requires valid database configuration before it listens. Container mode requires a database URL file and verified PostgreSQL TLS. The application opens its listener without an explicit initial database ping and runs no migrations itself. The local Compose stack still gates API startup on a healthy database and successful migration. [API startup](../../app/cmd/api/main.go#L32-L57) · [DB configuration](../../app/internal/config/database.go#L17-L100) · [Compose dependency chain](../../compose.yaml#L36-L75)
- `GET /healthz` returns HTTP 200 once the listener serves and checks process liveness independently of PostgreSQL. `GET /readyz` checks PostgreSQL connectivity with a two-second deadline and returns HTTP 503 on failure. A successful readiness response verifies connectivity. M4 must verify schema, grants, and CRUD separately. The HTTP drain and pool shutdown paths remain part of the existing contract. [Health endpoints](../../app/internal/handler/health.go#L9-L38) · [Shutdown](../../app/cmd/api/main.go#L38-L92)
- Preserve PostgreSQL `verify-full` hostname and CA verification, file-based container credentials, separate bootstrap, migration and runtime privileges, and the scoped grant on `services`. The current plaintext allowance applies only to explicit native loopback tests. M4 must establish the deployed equivalents of these controls and verify effective grants and TLS. [Client TLS](../../app/internal/config/database.go#L35-L71) · [Migration grant](../../app/cmd/migrate/main.go#L53-L65) · [Local container security boundary](009-local-container-security-boundary.md#decision)

## Consequences and validation criteria

| Stage | Required evidence |
| --- | --- |
| M3 local validation | Reviewable infrastructure source and repeatable local checks demonstrate the intended private topology, group references, port, attachment configuration, and closed ingress. An unexercised AWS control remains unverified. |
| M4 integrated runtime | Authorized deployment evidence confirms private application and PostgreSQL interfaces, verified TLS, restricted credentials and grants, successful migration, and end-to-end readiness and CRUD. A controlled database interruption yields readiness 503 while liveness stays 200. Restoration brings readiness and CRUD back. Verify graceful shutdown and retained data. |

M3 completion at the local infrastructure level leaves integrated functional acceptance pending M4. The staged approach calls for no database-free mode, dummy credentials, readiness override, or application-behavior change.
