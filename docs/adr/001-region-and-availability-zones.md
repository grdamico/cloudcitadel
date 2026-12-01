# ADR-001 — Region and Availability Zones

**Accepted** · Recorded 2026-11-30 · M1.7

## Context

The lab needs a European region and subnet coverage for the planned ALB and RDS.

## Options considered

A single zone would limit compatibility with the planned load balancer and DB subnet group. Multi-region deployment or workload replication would expand the availability scope and operating cost.

## Decision

Use eu-central-1 and two distinct Availability Zones. The lab selects eu-central-1a and eu-central-1b. An Application Load Balancer requires subnets in at least two zones, and a standard RDS DB subnet group also spans at least two zones. Future milestones plan a single application replica and a Single-AZ database. [AWS Application Load Balancer subnets](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/application-load-balancers.html), [AWS RDS in a VPC](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_VPC.WorkingWithRDSInstanceinaVPC.html)

## Consequences

The topology can support future multi-AZ workloads. Initial workload availability and recovery remain limited, and cross-region disaster recovery and high availability are outside the experimental scope.

## Validation criteria

Check the lab region and confirm that each subnet tier has one subnet in each zone. Confirm account-specific zone availability before an approved deployment.

Related [architecture requirements](../architecture/requirements.md) include N1.
