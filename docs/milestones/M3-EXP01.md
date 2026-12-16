# M3-EXP01 — AWS Emulator compatibility and architecture migration assessment

**APPROVED AND RECORDED** · 2026-12-16 · Owner decision on the read-only assessment

## Decision and baseline

**CONDITIONAL GO.** Evaluate AWS Emulator as a candidate infrastructure integration environment. Default adoption requires separate review. No CloudCitadel emulator execution has been verified. No real AWS deployment is authorized.

The assessment and subsequent Phase A intake used clean main at bd99e646507ae1979ea2ac74eec7411f44ed3fa8 (110 tracked files, five commits, no tags, local origin/main matched). The assessment checked formatting and Git whitespace, inspected source and historical reports and analyzed published test data. It did not rerun application or Terraform lifecycle tests.

## Owner decisions

| ID | Disposition and boundary |
| --- | --- |
| D1 | Approved experimental M3-EXP01 through M3-EXP06 alongside the mainline. |
| D2 | Approved A for real local software, B for emulated infrastructure and C for separately authorized AWS validation. |
| D3 | Approved v1.0.1285 for evaluation only. |
| D4 | Approved separate Terraform roots sharing modules. |
| D5 | Required externally disconnected emulator execution. |
| D6 | Preserve Go, Docker Compose and PostgreSQL. |
| D7 | Approved the eight evidence classes below. |
| D8 | Preserve blocked M2.8 and open M3.1-F01 with their existing criteria. |
| D9 | Preserve M3.2 Cost & Private Connectivity Design. |
| D10 | Conditional approval for zero-cost CI only. Paid runners, subscriptions and services require explicit approval. |
| D11 | Prepare [ADR-012 through ADR-017](../adr/README.md#proposed-decisions) for review. Each remains Proposed. |
| D12 | Proceed with [EXP02 Phase A](M3-EXP02.md). Stop before artifact downloads, builds, installation or configuration changes. |

## Architecture and evidence

[ADR index](../adr/README.md) records accepted 001–006 networking, 007 application, 008 port revision to TCP 18080, 009 container security, 010 staged acceptance and 011 Fargate. [M2.0](M2.0.md) establishes M0 and M1 completion despite earlier pending-review wording. [M1.8](M1.8.md) records 13 mocked cases, three companion checks and 48 Checkov passes. Three group attachments and VPC Flow Logs remain deferred to M3/M4 and M7 respectively.

[M2.4](M2.4.md), [M2.5](M2.5.md), [port remediation](M2.5-ADR-008.md), [M2.6](M2.6.md) and [M2.7](M2.7.md) document the local baseline. [Compose](../../compose.yaml) starts PostgreSQL 18.7, a separate migration and a loopback-published API. Retain UID 65532, read-only application roots, dropped capabilities, no-new-privileges, verified TLS and separate roles. Historical [coverage](../testing/coverage-report.md) was 413/468 statements. [M2.8](M2.8.md) remains blocked. [R1](M2.8-R1.md) recorded 458 findings including 2 CRITICAL and 98 HIGH PostgreSQL findings and 24 UNKNOWN across images. [R2](M2.8-R2.md) retained 40 blockers on the alternative. No replacement or exception was approved.

[M3.0](M3.0.md) and [M3.1](M3.1.md) closed design work. Fargate selection supersedes older open compute questions. Desired count stays zero before M4. F01 concerns unverified process privilege controls and blocks activation. No deployed ECS readiness incident was established. [Readiness](../../app/internal/handler/health.go) checks database connectivity within two seconds, independently of liveness. Schema and CRUD require separate tests.

```mermaid
flowchart LR
  A[Local Go and Compose] --> PG[(Local PostgreSQL)]
  B[Future emulator root] --> N[Shared network module]
  N --> E[Isolated AWS Emulator]
  C[Deferred CloudFront and WAF] --> ALB[Internal ALB]
  ALB --> ECS[Private Fargate]
  ECS --> DB[(Private RDS)]
```

## Resource and operation assessment

[Lab](../../infra/environments/lab/main.tf) uses eu-central-1a/b, 10.50.0.0/22 and six /26s. Terraform >=1.7.0, hashicorp/aws ~>6.0 locked at 6.74.0, one local network module, no data sources, aliases or explicit remote backend. The lab provider can resolve real AWS endpoints. Keep it outside B. A separate root gives independent provider and state boundaries with minimal duplication. A shared mode switch risks accidental cloud selection. Use fixtures only to diagnose gaps.

The table maps [main.tf](../../infra/modules/network/main.tf) and [security.tf](../../infra/modules/network/security.tf) under module.network to [provider source](https://github.com/hashicorp/terraform-provider-aws/tree/v6.74.0/internal/service/ec2). All EC2 entries have partial published control-plane evidence for [v1.0.1285](https://github.com/aws/aws-emulator/releases/tag/v1.0.1285), unknown traffic behavior and untested Terraform lifecycles. Repeated describes cover refresh and transition polling. Retain all declarations and investigate discrepancies.

| File and resource | Count | Operations and dependencies to verify |
| --- | ---: | --- |
| main:15 aws_vpc.this | 1 | CreateVpc, DescribeVpcs, DescribeVpcAttribute, ModifyVpcAttribute, DescribeNetworkAcls, DescribeSecurityGroups, DescribeRouteTables, DeleteVpc. Verify DNS and implicit defaults. |
| main:23 aws_subnet.this | 6 | CreateSubnet, DescribeSubnets, ModifySubnetAttribute, DescribeVpcs, DeleteSubnet. Verify availability, AZ and disabled public addressing. |
| main:34 aws_internet_gateway.this | 1 | CreateInternetGateway, AttachInternetGateway, DescribeInternetGateways, DetachInternetGateway, DeleteInternetGateway. Check transitions. |
| main:40 aws_route_table.tier | 3 | CreateRouteTable, DescribeRouteTables, DeleteRouteTable. Distinguish the implicit main table. |
| main:47 aws_route.public_ipv4 | 1 | CreateRoute, DescribeRouteTables, ReplaceRoute, DeleteRoute. Only public IPv4 default via gateway. |
| main:53 aws_route_table_association.subnet | 6 | AssociateRouteTable, DescribeRouteTables, ReplaceRouteTableAssociation, DisassociateRouteTable. Verify IDs and tier mapping. |
| security:24 aws_default_security_group.this | 1 | DescribeSecurityGroups, DescribeSecurityGroupRules, RevokeSecurityGroupIngress/Egress. Adopt, empty both sets and verify after refresh. |
| security:30 aws_security_group.tier | 3 | CreateSecurityGroup, DescribeSecurityGroups, DescribeSecurityGroupRules, RevokeSecurityGroupEgress, DeleteSecurityGroup. Reject residual unrestricted egress. |
| security:40 aws_vpc_security_group_egress_rule.tier | 2 | AuthorizeSecurityGroupEgress, DescribeSecurityGroupRules, ModifySecurityGroupRules, RevokeSecurityGroupEgress. |
| security:53 aws_vpc_security_group_ingress_rule.tier | 2 | AuthorizeSecurityGroupIngress, DescribeSecurityGroupRules, ModifySecurityGroupRules, RevokeSecurityGroupIngress. Verify paired group references on TCP 18080 and 5432, closed ALB ingress. |

Verify inline tags, CreateTags, DescribeTags and DeleteTags where applicable. Trace STS GetCallerIdentity and conditional IAM GetUser/ListRoles, EC2 DescribeRegions/DescribeAvailabilityZones. Investigate unexpected endpoint, interface or IPAM cleanup reads before expanding scope. Actual call paths remain unknown.

[Manifest](https://raw.githubusercontent.com/aws/aws-emulator-evaluation-suite/main/manifest.jsonl) assessment SHA-256 af1483a79c6ed0f2acc1c78d34e233419bcde081e013cba973786640b32a85e8 included just two ModifySecurityGroupRules references and three ReplaceRouteTableAssociation references. The [release scorecard](https://github.com/aws/aws-emulator/releases/download/v1.0.1285/scores.json.gz) recorded service-associated pass/fail/skip totals EC2 2282/525/3, STS 313/62/0 and IAM 1490/193/0. Wire mismatches included DescribeRouteTables, DescribeSecurityGroupRules and RevokeSecurityGroupEgress. Test filters, pagination, missing IDs and invalid requests independently. Published tests do not prove this lifecycle.

## Evidence and roadmap

Use VERIFIED_STATIC for source checks, VERIFIED_LOCAL_RUNTIME for observed local behavior, VERIFIED_EMULATOR for observed pinned simulations, DOCUMENTED_ONLY for published evidence, UNSUPPORTED for unavailable capabilities, DEFERRED_REAL_AWS for live requirements, FAILED for executed failures and NOT_TESTED for unexecuted tests. Retain baseline, version and date. [AWS limitations](https://docs.aws.amazon.com/emulator/latest/userguide/what-is-service.html) preclude IAM equivalence and Frankfurt availability conclusions.

| Workstream | Deliverable and human review gate |
| --- | --- |
| EXP01 | Approved assessment and decisions above. |
| EXP02 | Review supply chain, then separately authorize bootstrap and verify isolation before any Terraform integration. |
| EXP03 | After isolation acceptance, use offline provider mirror, ephemeral state and unchanged shared module. Require 26 items, independent discovery, refresh, no-op plan, updates, destroy and three clean runs. |
| EXP04 | Repeat real Go, race, coverage, PostgreSQL CRUD, migration failure/recovery, readiness, TLS, role and container tests. Preserve scanner failures. |
| EXP05 | After local acceptance and zero-cost confirmation, propose separate static, security, app and emulator jobs. No workflows exist yet. No OIDC, secrets or fallback. Fail closed, sanitize evidence and always clean up. |
| EXP06 | Review compatibility exclusions, ADRs and adoption. Retain static and local gates if declined. |

Each stage requires owner review. Roll back by discarding experimental sessions and reverting only approved experimental changes. [Requirements](../architecture/requirements.md) F2 and parts of N1/N3 use local runtime evidence. S1/S2 use static and future emulated configuration checks. F1/F3, S1–S4 enforcement and N1–N4 cloud outcomes require separate AWS approval. M3.2 retains private ECR/S3 access, logs, secret access, endpoint design and cost analysis. Later ECS, ELBv2, RDS, CloudFront, WAF and monitoring operations need fresh inventories when defined. No AWS resources were provisioned.
