# ADR-004 — Routing strategy

**Accepted** · Recorded 2026-11-30 · M1.7

## Context

The lab needs explicit routing by tier and a local-only fallback for new subnets.

## Options considered

A shared table would couple route changes across tiers. Dedicated tables make each tier’s allowed routes explicit.

## Decision

Attach one Internet Gateway. Create dedicated public, private application, and isolated database route tables and explicitly associate both subnets of each tier. Route public IPv4 default traffic through the gateway. Leave the two private tables and the VPC’s main table with their AWS-provided local routes only.

## Consequences

Only the public tier has an Internet Gateway route. Security groups provide workload-level filtering within the VPC.

## Validation criteria

Check six associations and confirm that the only declared external route is the public IPv4 default route. Verify AWS-created routing in a future approved environment.

Related [architecture requirements](../architecture/requirements.md) include S1 and S2.
