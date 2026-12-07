# ADR-009 — Local Container Security Boundary

**Accepted** · Recorded 2026-12-03 · M2.7

## Context

The Service Registry needs a reproducible Compose environment that preserves the local host boundary and separates application, migration, and database administration responsibilities.

## Options considered

A shared network and shared database credentials would simplify startup while granting the API database administration privileges. A shell-based runtime would simplify probes and increase the runtime contents. Explicit mode selection, isolated dependencies, and a standard-library probe preserve the intended boundary.

## Decision

Default to native `APP_MODE=local` with `127.0.0.1:18080`. Explicit `APP_MODE=container` binds to `0.0.0.0:18080` inside the container. Compose publishes the API only on host loopback TCP 18080. The API joins frontend and internal backend networks. PostgreSQL and the migration job join only the backend and publish no host ports.

Use PostgreSQL TLS with `verify-full` and a locally generated CA. The server certificate names `db`; PostgreSQL rejects plaintext TCP and uses SCRAM for TCP authentication. Mount credentials and certificates as local files. Keep the CA signing key on the host and the server private key available only to PostgreSQL. Separate bootstrap, migration and application roles. The application role receives CRUD privileges on `services` and is excluded from schema and migration administration.

Run separate non-root API and migration image targets with read-only root filesystems, all Linux capabilities dropped, and privilege escalation disabled. Use a named volume for PostgreSQL and the official database entrypoint lifecycle. Compose starts the migration job after database health and starts the API after the job exits successfully.

## Consequences

Container listening and host publishing are separate controls. An internal backend does not guarantee complete API egress isolation because the API also joins the frontend. Local file secrets and a local CA are development controls. Docker operators with host access remain trusted. Container networking does not demonstrate AWS runtime enforcement or RDS TLS. Compose startup conditions do not continuously enforce dependency health after startup.

## Validation criteria

Inspect effective bindings, network membership, hardening, TLS sessions, and role privileges. Exercise certificate and plaintext rejection, failed migration gating, CRUD, persistence, outage recovery, and graceful shutdown. See [ADR-007](007-service-registry-application-architecture.md), [ADR-008](008-application-port-revision.md), and the [M2.7 report](../milestones/M2.7.md).
