# ADR-016 — Fidelity and evidence classification

**Proposed** · 2026-12-16 · [M3-EXP01](../milestones/M3-EXP01.md) · [M3-EXP02](../milestones/M3-EXP02.md) · [Requirements S1, S2, S3, N3](../architecture/requirements.md)

## Context

Successful API responses can conceal behavioral gaps.

## Options

One aggregate status or separate evidence by execution environment.

## Decision and rationale

Use the eight EXP01 classes with date, revision, tool versions and assertion scope to prevent unsupported security conclusions.

## Consequences

Keep failed and untested cases visible across upgrades.

## Validation criteria

Audit reports for missing provenance and reject any AWS enforcement claim derived solely from emulation.
