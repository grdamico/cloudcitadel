# ADR-002 — VPC addressing strategy

**Accepted** · Recorded 2026-11-30 · M1.7

## Context

The lab needs address space for three subnet tiers and room for extensions.

## Options considered

A smaller VPC would leave less expansion space. A larger allocation would reserve more address space and could complicate future network integration.

## Decision

Use the IPv4 CIDR 10.50.0.0/22 with VPC DNS support and DNS hostnames enabled. Allocate /26 subnets and reserve the remaining space for future extensions.

## Consequences

Six /26 allocations leave ten /26 blocks unallocated. Evaluate overlap before connecting external networks.

## Validation criteria

Check the VPC CIDR and DNS settings, and confirm that all subnet CIDRs are contained and disjoint.

Related [architecture requirements](../architecture/requirements.md) include S1.
