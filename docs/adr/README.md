# Architecture Decision Records

Use an ADR for decisions that materially affect security, topology, availability, deployment, cost, or operations. Create a proposed record before implementation and review its alternatives and measurable acceptance criteria.

Name records `NNN-short-title.md` using ascending numbers. Include title, date, status, context, options, decision and rationale, consequences, and validation criteria. Link affected requirements and milestones.

Use **Proposed** while under review. Set **Accepted** after approval, or **Rejected** with a rationale if declined. When replacing an accepted decision, mark it **Superseded** and link the replacement in both records. Keep past rationale available for future readers.

## Accepted decisions

- [ADR-001 — Region and Availability Zones](001-region-and-availability-zones.md)
- [ADR-002 — VPC addressing strategy](002-vpc-addressing-strategy.md)
- [ADR-003 — Subnet design](003-subnet-design.md)
- [ADR-004 — Routing strategy](004-routing-strategy.md)
- [ADR-005 — Network security strategy](005-network-security-strategy.md)
- [ADR-006 — Egress strategy](006-egress-strategy.md)
- [ADR-007 — Service Registry Application Architecture](007-service-registry-application-architecture.md)
- [ADR-008 — Application Port Revision](008-application-port-revision.md)
- [ADR-009 — Local Container Security Boundary](009-local-container-security-boundary.md)
- [ADR-010 — Staged Application Deployment and Functional Acceptance](010-staged-application-deployment-and-functional-acceptance.md)
- [ADR-011 — ECS on Fargate Compute Architecture](011-ecs-on-fargate-compute-architecture.md)

## Proposed decisions

- [012 · Local-first development](012-local-first-development.md)
- [013 · AWS Emulator evaluation](013-aws-emulator-evaluation.md)
- [014 · Environment and state isolation](014-environment-and-state-isolation.md)
- [015 · Infrastructure and application testing](015-infrastructure-and-application-testing.md)
- [016 · Fidelity and evidence classification](016-fidelity-and-evidence-classification.md)
- [017 · Deferred real AWS validation](017-deferred-real-aws-validation.md)
