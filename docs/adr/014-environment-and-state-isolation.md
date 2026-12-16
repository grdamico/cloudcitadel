# ADR-014 — Environment and state isolation

**Proposed** · 2026-12-16 · [M3-EXP01](../milestones/M3-EXP01.md) · [M3-EXP02](../milestones/M3-EXP02.md) · [Requirements S4, N4](../architecture/requirements.md)

## Context

The lab provider can resolve real endpoints. Emulator resources disappear on shutdown.

## Options

Shared provider switch, separate roots or isolated fixtures.

## Decision and rationale

Use separate roots sharing the network module and disposable offline sessions. This separates credentials and state while retaining module parity.

## Consequences

Maintain root parity checks and discard state on process loss.

## Validation criteria

Reject external endpoints, remote backends, inherited identities and reused state. Demonstrate loopback-only operation.
