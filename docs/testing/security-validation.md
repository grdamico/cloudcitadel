# M2.8 runtime image security validation

**Security acceptance is blocked.** Trivy scanned all three approved images locally. The PostgreSQL image has 100 blocking HIGH or CRITICAL image-package findings. UNKNOWN findings remain for human review. No exceptions or suppressions were introduced.

| Image | Critical | High | Medium | Low | Unknown | With no listed fix |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| API | 0 | 0 | 0 | 0 | 4 | 0 |
| Migration | 0 | 0 | 0 | 0 | 4 | 0 |
| PostgreSQL 18.7 | 2 | 98 | 158 | 176 | 16 | 385 |

Counts are per image-package finding. Of the 100 blocking PostgreSQL findings, 28 list a fix and 72 have no listed fix. One CRITICAL finding is `CVE-2026-6653` on Debian `libxml2` at `2.12.7+dfsg+really2.9.14-2.1+deb13u3`. The Debian Security Tracker data supplied no fix. The other is `CVE-2025-68121` on Go stdlib `v1.24.6` in the upstream `/usr/local/bin/gosu`, with fixes listed from Go 1.24.13, 1.25.7 and 1.26.0-rc.3. This finding belongs to a helper in the PostgreSQL image. CloudCitadel's own binaries use the approved Go 1.27.4. The four UNKNOWN findings on each distroless image are Debian advisories for `ca-certificates` and `tzdata`. The raw reports preserve the remaining PostgreSQL UNKNOWN entries.

Review a separately approved, updated PostgreSQL image digest against the complete findings, and rerun TLS, role, persistence and image scans after any change. An upstream fix may leave other findings open. Any risk acceptance needs explicit human approval. The approved images and dependencies were preserved. No targeted first-party change could update these upstream components within the current authorization.

## Scanner, targets and retained evidence

[Official Trivy v0.76.2 release](https://github.com/aquasecurity/trivy/releases/tag/v0.76.2). The publication checksum file was verified against its published SHA-256 `802e4ac1418ed967cd3c4b901f4f71ca00b7363ede67778665a22d9f13f58c83`. The Linux amd64 tarball verified as `bc0fc726e017b8927a62b2d3531d7a84ee01769daf5c99ed866dced54089fdbf`. Trivy initialized vulnerability DB schema 2 and Java DB schema 1 from the default Aquasecurity registry mirrors. The vulnerability DB was updated 2026-12-03 07:07:50 UTC and downloaded 10:04:26 UTC. The Java DB was updated 01:02:28 UTC and downloaded 10:05:13 UTC on the same day. No Java target was detected. Scans completed between 11:07:03 and 11:07:10 CET.

| Linux amd64 target | Initial and final image/index digest | Scanned platform config ID |
| --- | --- | --- |
| `cloudcitadel-m27-review-api:m2.7` | `sha256:e38d3dc06f8832847aa6a3173e248920258541561f35aa3e5bc22012b3ed44fc` | `sha256:d99873f0ba3c74d3ee3b71ddfa450ab07053d7dd9d6c5be34bced846ab1a60c5` |
| `cloudcitadel-m27-review-migrate:m2.7` | `sha256:d65fa3afcc882d1858df96acbac4cbd3a4e35a72c878c8c82a333345b4edd2f0` | `sha256:57088799192833ec0a4b9d3f0d26cba045ac7799e023bfd90f59a5a547c206a8` |
| `postgres:18.7` | `sha256:64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328` | `sha256:71351f08f4be0e8675d0c8c35c7613b37a8e247e1a346e87ae06592cfa6e2b63` |

Trivy identified five Debian packages per distroless image, plus eight Go packages in the API, two in its probe, and ten in the migration binary. In PostgreSQL it reported 148 Debian packages and four Go packages in `gosu`. No separate native PostgreSQL binary target appeared, so native server vulnerability coverage is bounded by the package detections in the report.

The executed scan was local and used an exported Docker archive for each image. All severity levels and unfixed findings were included. A clean process environment and an explicit empty ignore file excluded inherited suppressions. The scanner noted some severities came from other vendors. The raw JSON preserves source and severity provenance.

```bash
trivy --cache-dir "$evidence/cache" image --input "$evidence/$image.tar" \
  --scanners vuln --severity UNKNOWN,LOW,MEDIUM,HIGH,CRITICAL \
  --ignorefile /dev/null --ignore-unfixed=false --list-all-pkgs \
  --skip-db-update --skip-java-db-update --offline-scan --format json --output "$evidence/$image.json"
```

The three scanner invocations returned 0 for successful scan execution. That exit status did not evaluate project acceptance. For reproduction, `bash scripts/local/scan-m28-images.sh` verifies the same scanner artifact, initializes fresh databases, scans all images and exits 2 when HIGH, CRITICAL or pending UNKNOWN findings remain. The original machine-readable evidence is retained in `/tmp/cloudcitadel-m28-scan`, including `api.json`, `migrate.json`, `postgres.json`, identities, and `findings.tsv` with each finding's package, version, fix availability, source and review status. Image archives were deleted after inspection. Scanner binaries and database caches remain outside the repository. [Milestone report](../milestones/M2.8.md)

## R1 triage reference

The [R1 triage](vulnerability-triage.md) and [finding matrix](vulnerability-triage.csv) distinguish the original scanner snapshot above from separately consulted public advisory evidence. R1 made no new scan, image change, severity change or exception. Security acceptance remains blocked. [R1 report](../milestones/M2.8-R1.md)

## R2 PostgreSQL candidate evaluation

Fresh R2 PostgreSQL scans used one frozen Trivy snapshot. Historical API and migration scan results continue to apply to their previously recorded images. Neither evaluated PostgreSQL digest passed the blocking severity gate. The experiment preserved the approved pin and all scanner findings. [R2 evaluation](postgresql-candidate-evaluation.md) · [Finding differential](postgresql-candidate-findings.csv)

## Human decision — 2026-12-03

The owner approved and closed M2.8-R2 after confirmation of all 15 evaluation criteria. M2.8 remains **WAITING FOR UPSTREAM REMEDIATION**. The approved PostgreSQL 18.7 Debian pin remains in use with 100 blocking findings, and the evaluated Alpine digest remains a documented alternative with 40 blocking findings. The owner suspended further experiments and active remediation. The existing CRITICAL and HIGH gate and explicit UNKNOWN review requirement remain in force, with no suppressions, exceptions, or accepted risks. Future image evaluation and any replacement require explicit human authorization. [R2 acceptance](../milestones/M2.8-R2.md#human-acceptance-and-suspension--2026-12-03) · [M2.8 resumption conditions](../milestones/M2.8.md#human-decision-and-current-status--2026-12-03)
