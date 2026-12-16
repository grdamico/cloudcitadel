# ADR-013 — AWS Emulator evaluation

**Proposed** · 2026-12-16 · [M3-EXP01](../milestones/M3-EXP01.md) · [M3-EXP02](../milestones/M3-EXP02.md) · [Requirements F3, S1, S2](../architecture/requirements.md)

## Context

Mocks cannot demonstrate provider lifecycle behavior.

## Options

Mocks alone, pinned emulation or live provisioning.

## Decision and rationale

Evaluate v1.0.1285 behind isolation gates. Retain mocks because service fidelity varies.

## Consequences

Reassess upgrades and retain operation-level gaps.

## Validation criteria

Require EXP02 isolation and EXP03 discovery, updates, no-op refresh and clean destruction across three fresh sessions before adoption review.
