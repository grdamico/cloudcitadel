# Architecture overview

The target public application path is client → CloudFront with AWS WAF → CloudFront VPC Origin → internal Application Load Balancer → private Go API. The API accesses PostgreSQL through a separate private database tier.

| Trust boundary | Proposed control | Trade-off or decision to review |
| --- | --- | --- |
| Internet to edge | CloudFront serves public HTTPS and AWS WAF evaluates public requests. | Decide domain, certificates, caching rules, and WAF policy. Authenticated or sensitive responses need explicit cache handling. |
| Edge to VPC | A CloudFront VPC Origin reaches an internal load balancer. Limit listener access to the approved origin path. | Verify service and region compatibility, traffic restrictions, and TLS options before adopting it. |
| Load balancer to application | Private application subnets and security groups limit application ingress to the load balancer on approved ports. | Select compute based on availability, lifecycle, egress, operations, and cost. |
| Application to database | Private RDS PostgreSQL accepts connections from the application tier on the configured database port. | Decide credentials, rotation, TLS, and backup and restore targets. The initial database is planned as Single-AZ. |
| Deployment to AWS control plane | GitHub Actions exchanges OIDC identity for scoped AWS roles with short-lived credentials. | Decide trust conditions, role boundaries, environment approvals, and Terraform state protection. |

## Experimental validation boundaries

The [EXP03 reconciliation](../milestones/M3-EXP03.md#phase-f--final-reconciliation) covers three fresh 26-item network lifecycles in AWS Emulator v1.0.1285. The [emulator root](../../tests/infrastructure/emulator/network/main.tf) uses a byte-identical copy of the shared network module with session credentials, explicit loopback endpoints, verified TLS, an offline mirror and disposable local state. The disconnected container has no route to the application or AWS. Independent EC2 queries verify configuration and relationships only.

The local Go and PostgreSQL stack remains separate. EXP04 is the proposed next review of application behavior. The [lab root](../../infra/environments/lab/main.tf) remains reserved for its original target. Live routing, filtering, identity and workload claims require separate AWS approval. The [experimental roadmap](../milestones/M3-EXP01.md#evidence-and-roadmap) retains EXP05 for automation design and EXP06 for adoption review.

## M1.7 Terraform foundation

The lab configures one IPv4 VPC in eu-central-1 with DNS support and DNS hostnames enabled. The 10.50.0.0/22 allocation contains six /26 subnets, with public, private application, and isolated database tiers in each of two Availability Zones. Automatic public IP assignment is disabled throughout. The two-zone layout supports the planned ALB and RDS subnet placement. The initial workload design uses one application replica and a Single-AZ database.

Each tier has a dedicated route table and explicit subnet associations. The public table has a default IPv4 route through the Internet Gateway. The application, database, and VPC main tables have local routes only. The public subnets are reserved for potential egress infrastructure. NAT, Elastic IP addresses, and VPC endpoints are deferred until workload requirements justify them.

Under [ADR-008](../adr/008-application-port-revision.md), the dedicated security groups permit ALB-to-application TCP 18080 and application-to-database TCP 5432 through group references. ALB ingress stays closed until M5, when the listener rule can reference the CloudFront-managed VPC Origin security group. The default Network ACL is retained. Future workloads use the dedicated security groups.

Terraform uses local state. AWS infrastructure, workloads, and the public edge have yet to be deployed, and runtime connectivity and security checks remain pending.

See the [accepted ADRs](../adr/README.md), [lab validation instructions](../../infra/environments/lab/README.md), [requirements](requirements.md), and [testing strategy](../testing/strategy.md).
