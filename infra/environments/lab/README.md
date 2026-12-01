# CloudCitadel lab network

The lab root module uses the default local Terraform backend. It requires Terraform 1.7 or later and the HashiCorp AWS provider 6.x. The provider is configured for eu-central-1. Initialization needs access to the provider registry or a pre-populated provider mirror. Keep generated state and plans local.

From the repository root, check formatting and validate the lab configuration.

```sh
terraform fmt -check -recursive
terraform -chdir=infra/environments/lab init -backend=false -lockfile=readonly
terraform -chdir=infra/environments/lab validate
```

These commands require no AWS credentials. After initialization, validation runs locally with the installed provider schema. The checked-in M1.8 suite uses a mocked AWS provider. See the [M1.8 report](../../../docs/milestones/M1.8.md) for the suite, inventory check, Checkov command, and verified results.

## Future deployment inventory

| Terraform-managed items | Count |
| --- | ---: |
| IPv4 VPC | 1 |
| Subnets | 6 |
| Internet Gateway | 1 |
| Dedicated route tables | 3 |
| Public IPv4 default route | 1 |
| Explicit subnet route table associations | 6 |
| Dedicated security groups | 3 |
| Security group rules | 4 |
| Subtotal created or configured directly by Terraform | 25 |
| AWS-created default security group adopted by Terraform | 1 |
| Total | 26 |

AWS supplies the VPC main route table, default Network ACL, and local routes as implicit defaults. AWS also creates the default security group. Terraform adopts it using `aws_default_security_group` and sets both ingress and egress to empty. Workloads use the three dedicated groups.

## M1.7 verification and review

Preliminary validation passed with Terraform 1.17.2 on Linux amd64. The repository-wide formatting check passed, backend-disabled initialization installed HashiCorp AWS provider 6.74.0, and Terraform validated the lab configuration. The [provider lock file](.terraform.lock.hcl) records the selected version and checksums.

Static review found the configuration consistent with all six [approved ADRs](../../../docs/adr/README.md). The review covered the region and Availability Zones, VPC addressing and DNS settings, subnet layout, route tables and associations, security group rules, and egress policy. M1.8 subsequently verified the local mocked suite and inventory. After approved remediation, Checkov 3.4.14 scanned 26 managed items and reported 48 passes and four deferred findings. All 13 Terraform cases and three companion checks passed. The remediation adds no paid AWS service. Human review remains pending.

Before an approved deployment, confirm that the selected Availability Zones are available to the target account and check the VPC CIDR for overlap with any networks the lab will connect to. Future workload connectivity and the CloudFront origin integration require decisions in their respective milestones. AWS deployment and runtime network validation remain pending.
