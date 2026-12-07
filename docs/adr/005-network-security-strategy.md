# ADR-005 — Network security strategy

**Accepted** · Recorded 2026-11-30 · M1.7 · Refined and approved in M1.8 on 2026-12-01

## Context

The lab needs explicit permissions for future load balancer, application, and database traffic.

## Options considered

CIDR-based permissions would grant access based on subnet membership. Security group references scope access to resources associated with specific groups.

## Decision

[ADR-008](008-application-port-revision.md) supersedes only the original application port below. The active application port is TCP 18080.

Create sg-alb, sg-app, and sg-db. Permit sg-alb to sg-app over TCP 8080 and sg-app to sg-db over TCP 5432, using matching egress and ingress rules with security group references. Keep ALB ingress closed and allow no unrestricted outbound, public SSH, or direct public database access. Retain the default Network ACL and use dedicated groups for future workloads.

The approved identifiers are Terraform keys and AWS `Name` tags. AWS group names use the `cloudcitadel-` prefix because the EC2 API reserves names beginning with `sg-`. [AWS CreateSecurityGroup](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_CreateSecurityGroup.html)

In M1.8, describe each dedicated rule with its intended communication, source, destination, protocol, and port. AWS creates the VPC default security group automatically. Terraform adopts it with `aws_default_security_group` and enforces empty ingress and egress rules.

In M5, evaluate and add an ALB listener ingress rule scoped to the CloudFront-managed VPC Origin security group after service integration and listener settings are confirmed.

## Consequences

Security group associations determine tier access. The default ACL is retained and the restricted default security group is reserved from workload use. Adoption removes any existing default-group rules, so verify attachments before an approved deployment to an existing VPC. The refinement requires no paid AWS service. ALB ingress remains closed in the foundation.

## Validation criteria

Check for exactly the two directional flows and their four described rules. Assert the adopted default group belongs to the lab VPC and has zero ingress and egress rules. Verify workload attachments in M3 and M4 and runtime connectivity and denials in a future approved environment.

Related [architecture requirements](../architecture/requirements.md) include S1 and S2.
