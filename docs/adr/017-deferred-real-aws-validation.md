# ADR-017 — Deferred real AWS validation

**Proposed** · 2026-12-16 · [M3-EXP01](../milestones/M3-EXP01.md) · [M3-EXP02](../milestones/M3-EXP02.md) · [Requirements F1, F3, S1–S4, N1–N4](../architecture/requirements.md)

## Context

Real runtime, identity and traffic enforcement require separate evidence.

## Options

Automatic promotion or explicit human authorization.

## Decision and rationale

Require separate scope, budget, identity and teardown approval before AWS activity. Preserve ADR-010 and ADR-011 staging to protect existing gates.

## Consequences

M2.8 remains blocked and M3.1-F01 remains open. M3.2 retains cost and private connectivity design.

## Validation criteria

Verify no local success authorizes cloud deployment. Require separate AWS evidence for routing, IAM, availability and runtime controls.
