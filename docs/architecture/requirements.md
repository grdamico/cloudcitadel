# Architecture requirements

These requirements describe the target system. The acceptance conditions are proposed and have no execution results at M0.

| ID | Type | Requirement | Proposed acceptance condition |
| --- | --- | --- | --- |
| F1 | Functional | Serve the public API through CloudFront over HTTPS. | A designated endpoint returns the documented status and response through the edge from an external client. |
| F2 | Functional | Support PostgreSQL-backed API operations. | An integration test writes and reads a record through the API and verifies the documented failure response when the database is unavailable. |
| F3 | Functional | Automate infrastructure and application deployment. | An approved workflow provisions or updates an approved test environment and deploys a version confirmed by a smoke test. |
| S1 | Security | Keep the load balancer, application, and database private. | Configuration checks show an internal load balancer, no public addresses on application workloads, and RDS public access disabled. External probes cannot reach tier endpoints directly. |
| S2 | Security | Enforce explicit tier-to-tier permissions. | Reachability evidence covers an allowed load-balancer-to-API path and API-to-RDS path, plus denied paths from an unrelated workload to the API and database and from the load balancer to the database. |
| S3 | Security | Apply the edge protection policy. | A benign request reaches the application and a controlled request matching a test WAF rule is blocked with a corresponding log record. |
| S4 | Security | Use scoped, temporary deployment credentials. | An approved GitHub identity assumes its role through OIDC. An identity outside the configured trust policy is denied, and an approved role is denied an action outside its scope. |
| N1 | Reliability | Define and verify availability and data recovery targets. | An approved recovery exercise measures restoration time and data loss against the agreed RTO and RPO. Targets are pending. |
| N2 | Performance | Meet agreed latency and error-rate targets at a defined workload. | A k6 run applies explicit pass/fail thresholds for p95 latency and error rate at the agreed request rate and duration. Targets are pending. |
| N3 | Operability | Make application, edge, and deployment failures diagnosable. | A controlled failed request and failed deployment produce actionable records accessible to the authorized operator. |
| N4 | Cost | Keep AWS experiments within an approved budget and lifetime. | Record an estimate, review actual spend, and verify cleanup of temporary resources. The budget and review cadence are pending. |

## Milestone security acceptance criteria

These future checks follow the approved [M1.8 deferrals](../milestones/M1.8.md#approved-deferrals).

| Milestone | Requirement | Acceptance criterion |
| --- | --- | --- |
| M3 | S2 | Verify the internal ALB is associated with `sg-alb` and the private application workload interfaces with `sg-app`. Verify neither uses the default group. |
| M4 | S2 | Verify private PostgreSQL is associated with `sg-db` and does not use the default group. |
| M7 | N3, N4 | Before implementing VPC Flow Logs, record the proposed destination, traffic capture scope (accepted, rejected, or both), retention, access permissions, and expected AWS costs. Obtain approval for the design before deployment. |
