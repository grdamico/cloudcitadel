# ADR-008 — Application Port Revision

**Accepted** · Recorded 2026-12-02 · M2.5 remediation

## Context

The original network and application designs selected TCP 8080. During M2.5, an unrelated Docker container occupied that port on all host interfaces, preventing the API smoke test from starting.

## Options considered

| Option | Decision | Rationale |
| --- | --- | --- |
| Retain 8080 | Rejected | The existing host listener blocks local validation. |
| Adopt 8081 | Rejected | The owner selected 18080 as the shared application port. |
| Adopt 18080 | Accepted | Provides a fixed port for the current scaffold and future deployment configuration. |
| Use dynamic ports in all environments | Rejected | A fixed application port keeps listener, target group, and security group configuration consistent. |

## Decision

Use TCP 18080 for the application. Bind the local API to `127.0.0.1:18080` by default and retain loopback-only local access. Use TCP 18080 for ALB-to-application traffic and future application containers and target groups. Preserve PostgreSQL TCP 5432, public HTTPS TCP 443, and all existing security boundaries.

This decision supersedes only the application port in [ADR-005](005-network-security-strategy.md) and [ADR-007](007-service-registry-application-architecture.md). Port selection is operational. Network exposure depends on listener binding, routing, and security group permissions.

## Consequences

Local clients and future target groups must use the revised port. The ALB egress and matching application ingress rules retain their security group references. A future host process could still occupy port 18080. Dynamic ports remain a possible test-isolation strategy that requires separate approval.

## Validation criteria

Verify the fixed loopback binding and rejection of the superseded port. Exercise liveness, readiness, database failure and recovery, and graceful shutdown against disposable PostgreSQL. Regress the mocked Terraform security-group rules, check the unchanged 26-item inventory, and confirm the four approved Checkov deferrals remain visible. Review [M2.5 remediation evidence](../milestones/M2.5-ADR-008.md) and [requirements S1 and S2](../architecture/requirements.md).
