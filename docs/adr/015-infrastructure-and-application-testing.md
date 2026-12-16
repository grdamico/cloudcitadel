# ADR-015 — Infrastructure and application testing

**Proposed** · 2026-12-16 · [M3-EXP01](../milestones/M3-EXP01.md) · [M3-EXP02](../milestones/M3-EXP02.md) · [Requirements F2, N1, N3](../architecture/requirements.md)

## Context

API simulation gives no PostgreSQL execution evidence.

## Options

Simulated dependencies or real local containers alongside independent emulation.

## Decision and rationale

Keep Go and PostgreSQL on Compose to exercise actual migrations, TLS and grants.

## Consequences

Local runtime checks remain mandatory independently of infrastructure results.

## Validation criteria

Show CRUD persistence, migration recovery and readiness 200 to 503 to 200 while liveness stays healthy.
