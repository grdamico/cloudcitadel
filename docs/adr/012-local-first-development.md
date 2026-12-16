# ADR-012 — Local-first development

**Proposed** · 2026-12-16 · [M3-EXP01](../milestones/M3-EXP01.md) · [M3-EXP02](../milestones/M3-EXP02.md) · [Requirements F2, F3, N4](../architecture/requirements.md)

## Context

Cloud expenditure is deferred while application development continues.

## Options

Cloud-first testing or independent local validation.

## Decision and rationale

Run static checks and the existing local stack by default. This keeps development independent of account access.

## Consequences

Some production requirements remain outstanding.

## Validation criteria

Repeat local tests without AWS configuration or paid CI.
