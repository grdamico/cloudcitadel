# ADR-011 — ECS on Fargate Compute Architecture

**Accepted** · Approved 2026-12-07 · M3.1

## Context

The owner selected ECS on Fargate for the CloudCitadel lab. The existing private topology, fixed TCP 18080 contract, and staged acceptance boundary are governed by ADR-005, ADR-008, and ADR-010. This record formalizes the compute configuration and activation gates. [M3.1 owner decisions](../milestones/M3.1.md#owner-approved-decisions)

## Options considered within Fargate

Use one API replica service and an explicitly invoked migration task. Running migrations in the API startup path would couple task replacement to schema changes and broaden the API's database permissions. For architecture, X86_64 matches retained Linux amd64 evidence. ARM64 remains a future option requiring artifact and runtime validation. Keep the service at zero before M4 and activate one replica when its gates pass. [Build evidence](../milestones/M2.7.md#baseline-and-build)

## Decision

Use on-demand Linux X86_64 Fargate platform version 1.4.0 in one lab ECS cluster. Start with task-level 256 CPU units and 512 MiB for the API and migration, and validate both sizes by measurement. Use separate task families, identities, credentials, permissions, and network boundaries.

Place tasks in the two private application subnets using `awsvpc`, without public IPs or the default SG. Attach `sg-app` to API task ENIs. Use an internal ALB in both private application subnets with `sg-alb` and IP targets on HTTP TCP 18080. Keep listener ingress closed. M3.7 will decide the final ALB health check. Provide the separately invoked migration task with scoped access and no ingress or target registration. [Network security](005-network-security-strategy.md#decision) · [Application port](008-application-port-revision.md#decision)

Keep the existing startup, liveness, readiness, and database security contracts. Preserve `DATABASE_URL_FILE`, verified hostname and CA TLS, separate database roles, immutable images, non-root execution, read-only roots, and dropped capabilities. Final secret retrieval is deferred to IAM and database integration. F01 remains open as an activation gate. Local implementation may proceed in its designated milestone. Any future isolated diagnostic run requires separate authorization. [F01 record](../milestones/M3.1.md#security-controls-and-m31-f01)

Stage the API service at zero desired tasks before M4. Activate one replica only after applicable gates pass. Use rolling deployment with minimum healthy 100%, maximum 200%, circuit breaker and rollback enabled, and initial 30-second stop timeout and target deregistration delay. ECS rollback restores the task revision. Database rollback requires its own approved recovery procedure.

## Consequences and validation

- A zero-task service allows configuration validation. Live task and ALB evidence remain pending. One steady-state replica has limited availability, and replacement can temporarily require a second task.
- M3.2 remains dedicated to cost and private connectivity design. ECS and ALB implementation stay in their designated milestones. Verify configuration and negative security assertions locally in the applicable implementation milestones.
- In M4, measure task sizing, verify migration before service activation, and test workload identity, TLS, readiness, CRUD, failure recovery, deployment, rollback, and drain behavior. Follow the [ADR-010 validation boundary](010-staged-application-deployment-and-functional-acceptance.md#consequences-and-validation-criteria).
- F01 requires runtime evidence and explicit disposition before activation. Preserve the M2.8 security gate. AWS provisioning requires separate approval of architecture, costs, and cleanup. [M3.1 dependencies](../milestones/M3.1.md#remaining-dependencies)
