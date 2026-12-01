# Testing strategy

Use the least expensive layer that can demonstrate a requirement. Local tests and mocked infrastructure checks run first. Live tests require an approved AWS environment and a defined cleanup plan.

| Layer | Tools | Proposed checks |
| --- | --- | --- |
| Application unit | Go testing, Testify | Verify handlers, input validation, and error handling using controlled dependencies. |
| Local integration | Docker, Testcontainers | Exercise the API against disposable PostgreSQL, including a persistence round trip and database failure behavior (F2). |
| Infrastructure configuration | Terraform Test | Check subnet placement, route tables, security groups, internal load balancer configuration, and RDS public-access settings with mocks where supported (S1, S2). |
| Infrastructure acceptance | Terratest | Inspect deployed resources and run edge smoke tests, controlled WAF cases, and deployment identity checks (F1, F3, S1, S3, S4). |
| Network boundaries | AWS VPC Reachability Analyzer and controlled connectivity checks | Test allowed and denied paths. Use live probes for behavior outside the analyzer’s supported scope (S1, S2). |
| Security scanning | Checkov and Trivy | Scan applicable IaC, dependencies, and images. Define severity gates and document approved exceptions before enabling enforcement. |
| Performance | Grafana k6 | Measure latency and errors through the edge at a defined request rate and duration with explicit pass/fail thresholds (N2). |
| Operations | Approved recovery, failure, and cleanup exercises | Measure recovery against agreed targets, confirm failure records, and review the cost and teardown of the test environment (N1, N3, N4). |

For network checks, record source, destination, protocol, port, expected result, and observed evidence. Exercise CloudFront-to-origin via an end-to-end request, load balancer-to-API on the listener target port, and API-to-RDS on the database port. Check direct external access to internal endpoints, an unrelated workload’s access to both private tiers, and load balancer-to-database access. Prove the relevant endpoint is healthy through an allowed path so an outage cannot pass a denial test.

Track test results against the [architecture requirements](../architecture/requirements.md). Capture environment, revision, expected and observed results, and limitations. M1.8 verified 13 Terraform Test cases and three companion checks against the network foundation. After approved remediation, Checkov 3.4.14 scanned 26 managed items with 48 passes, four approved deferrals, zero skips, and zero parsing errors. Regression checks retain the original permissions and verify that the adopted default security group has zero ingress and egress rules. The deferred findings remain visible. The mocked checks provide configuration evidence. AWS runtime and application tests remain pending. See the [M1.8 traceability matrix](m1.8-traceability.md) and [execution report](../milestones/M1.8.md).
