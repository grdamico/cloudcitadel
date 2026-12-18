# CloudCitadel

![CloudCitadel banner](docs/assets/cloudcitadel-banner.webp)

**Public access. Private infrastructure.**

CloudCitadel is an experimental engineering project that explores how to serve an internet-accessible application on AWS while keeping its application and database infrastructure private. The guiding principle is to expose the application and keep its infrastructure private.

The project aims to control ingress, limit network access between tiers, automate provisioning and deployment, and verify security boundaries with repeatable tests. Local and mocked tests are preferred when they can provide the required evidence.

## Architecture

The target request path is CloudFront with AWS WAF → CloudFront VPC Origin → internal Application Load Balancer → private Go API → private RDS for PostgreSQL. GitHub Actions with AWS OIDC is planned for deployment.

M1 implements the Terraform network foundation in the lab. Its 26 managed items cover the VPC, subnets, routing, and security groups, including the AWS-created default group configured with empty ingress and egress. Local regression validation passed 13 mocked Terraform cases and three companion checks. Checkov reported 48 passes and the four findings deferred to M3, M4, and M7. AWS deployment and runtime security validation remain pending. [Lab configuration](infra/environments/lab/README.md) · [M1 closeout](docs/milestones/M1.md) · [Architecture overview](docs/architecture/overview.md)

## Architectural Decisions & Trade-offs

| Decision | Rationale | Trade-off |
| --- | --- | --- |
| [Single region: eu-central-1](docs/adr/001-region-and-availability-zones.md) | European deployment and broad AWS service availability | No cross-region disaster recovery |
| [Two Availability Zones](docs/adr/001-region-and-availability-zones.md) | Satisfy ALB and RDS subnet requirements without duplicating application workloads | Networking redundancy does not guarantee application availability |
| [VPC CIDR 10.50.0.0/22](docs/adr/002-vpc-addressing-strategy.md) | Sufficient address space for the experimental environment and future extensions | Potential CIDR overlap with external networks must be evaluated |
| [Six /26 subnets](docs/adr/003-subnet-design.md) | Separate public, application, and database networking responsibilities | Additional network segmentation to manage |
| [Dedicated route tables](docs/adr/004-routing-strategy.md) | Explicit control over network paths and external connectivity | Additional routing configuration |
| [Security Group references](docs/adr/005-network-security-strategy.md) | Least-privilege communication between application components without relying on fixed IP addresses | Requires careful control of Security Group associations |
| [Default-deny external egress](docs/adr/006-egress-strategy.md) | Minimize unnecessary connectivity and infrastructure costs | External service dependencies require explicit connectivity decisions |

Private workload placement, tier separation, and least privilege are architectural requirements. AWS subnet placement constraints for the planned ALB and RDS DB subnet group drive the two-zone layout. The experiment limits complexity and cost by planning one application replica and a Single-AZ database, leaving full high availability outside the initial scope.

Public subnets have an Internet Gateway route and are reserved for potential future egress infrastructure. They contain no public workloads, and automatic public IP assignment is disabled on all six subnets. The foundation has no external service dependencies, so NAT Gateways and VPC Endpoints are deferred. When private connectivity is required and economically justified, prefer Gateway Endpoints for supported services and evaluate Interface Endpoints before adding NAT.

## Technology stack

AWS, Terraform, Go, PostgreSQL, Docker, and GitHub Actions. The [testing strategy](docs/testing/strategy.md) maps proposed tools to the application and infrastructure checks.

## Local Service Registry

Run `bash scripts/local/setup.sh` and `docker compose up --build --wait` from the repository root. The API is available at `http://127.0.0.1:18080`. Use `docker compose down` to stop the stack and retain PostgreSQL data. [Local setup and validation](docs/milestones/M2.7.md#run-locally)

## Roadmap

| Milestone | Scope | Status |
| --- | --- | --- |
| [M0](docs/milestones/M0.md) | Architecture design and project initialization | Complete |
| [M1](docs/milestones/M1.md) | Terraform network foundation, security remediation, and final review | Complete per the owner-approved [M2.0 baseline](docs/milestones/M2.0.md). Four approved deferrals remain. Live AWS verification is pending. |
| [M2](docs/milestones/M2.8.md#human-decision-and-current-status--2026-12-03) | Go REST API and local application testing | Local implementation validated. M2.8 remains open pending upstream remediation and human disposition of UNKNOWN findings. |
| [M3](docs/milestones/M3.0.md) | Private application deployment | M3.0 approved and closed. [M3.1 compute design](docs/milestones/M3.1.md) approved and closed. M3.2 is next for cost and private connectivity design. F01 remains an activation gate. AWS deployment requires separate approval. |
| [M4](docs/architecture/requirements.md#milestone-security-acceptance-criteria) | Private PostgreSQL integration | Planned. Integrated application acceptance is deferred to M4. |
| M5 | CloudFront, WAF, and VPC Origins | Planned |
| M6 | Automated infrastructure and application deployment | Planned |
| [M7](docs/architecture/requirements.md#milestone-security-acceptance-criteria) | Security and reachability validation | Planned |
| M8 | Architecture evaluation, performance testing, and documentation | Planned |

## Local-first experimental workstream

The owner approved the [experimental roadmap](docs/milestones/M3-EXP01.md). [M3-EXP02](docs/milestones/M3-EXP02.md#formal-closure) is complete. On 2026-12-18 the owner approved and closed Phases E and F and completed [M3-EXP03](docs/milestones/M3-EXP03.md#formal-closure). The pinned emulator passed 52 Terraform criteria, 20 override checks and three independent lifecycles of all 26 managed network items using the unchanged shared module.

[Outstanding limitations](docs/milestones/M3-EXP03.md#outstanding-risks-and-future-verification) include publisher authentication, interruption recovery and real AWS enforcement. Project-wide AWS Emulator adoption remains subject to M3-EXP06. M3-EXP04 is recommended next and has not started. M3.2 remains the next mainline design milestone. Real AWS deployment is unauthorized.

## AI-Assisted Development

CloudCitadel follows a human-directed, AI-assisted software engineering workflow. The engineer defines and reviews architectural decisions, requirements, security constraints, and acceptance criteria before implementation. AI coding agents assist with implementation, documentation, and test execution within explicitly approved milestones.

Generated implementations are subject to automated validation and human review. The workflow combines engineering fundamentals with AI-assisted development while maintaining architectural ownership, traceability, and accountability.

## License

[Apache License 2.0](LICENSE)
