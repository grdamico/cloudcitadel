# ADR-003 — Subnet design

**Accepted** · Recorded 2026-11-30 · M1.7

## Context

Public, application, and database tiers require independent routing across both zones.

## Options considered

Shared subnets would couple routing policies. Dedicated subnets allow each tier to retain its own routing policy.

## Decision

Create the following six subnets. Disable automatic public IP assignment on all of them. Reserve the public tier for potential future egress infrastructure.

| Subnet | CIDR | Lab zone |
| --- | --- | --- |
| public-a | 10.50.0.0/26 | eu-central-1a |
| public-b | 10.50.1.0/26 | eu-central-1b |
| private-app-a | 10.50.0.64/26 | eu-central-1a |
| private-app-b | 10.50.1.64/26 | eu-central-1b |
| isolated-db-a | 10.50.0.128/26 | eu-central-1a |
| isolated-db-b | 10.50.1.128/26 | eu-central-1b |

## Consequences

Tier boundaries are explicit and require six subnet associations. The public subnets contain no workloads in this milestone.

## Validation criteria

Check all six CIDRs, zone placements, and public IP settings.

Related [architecture requirements](../architecture/requirements.md) include S1.
