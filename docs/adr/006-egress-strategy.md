# ADR-006 — Egress strategy

**Accepted** · Recorded 2026-11-30 · M1.7

## Context

The network foundation has no workload dependencies that need external access.

## Options considered

NAT provides broad outbound connectivity and adds cost. Gateway and Interface Endpoints serve specific private connectivity needs and have different cost and operational profiles.

## Decision

Use default-deny external egress. Create no NAT Gateway, Elastic IP addresses, Interface Endpoints, or Gateway Endpoints in M1.7. Prefer Gateway Endpoints for supported services when private connectivity is needed and economically justified. Evaluate Interface Endpoints before introducing a NAT Gateway.

## Consequences

Future workload dependencies require explicit connectivity and cost decisions before deployment.

## Validation criteria

Check that the Terraform resource inventory contains no egress infrastructure beyond the public-tier Internet Gateway and route. Evaluate actual service dependencies and costs in later milestones.

Related [architecture requirements](../architecture/requirements.md) include S2 and N4.
