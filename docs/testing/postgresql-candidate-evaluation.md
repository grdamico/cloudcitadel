# PostgreSQL candidate evaluation

Evaluated on 2026-12-03 under the M2.8-R2 authorization. The current Compose pin remains B0. Both scanned images fail the requirement for zero unresolved CRITICAL or HIGH findings. [Milestone report](../milestones/M2.8-R2.md)

## Candidate discovery and provenance

| Field | B0 approved baseline | C2 official alternative |
| --- | --- | --- |
| Registry and advertised tag | `docker.io/library/postgres:18.7` | `docker.io/library/postgres:18.7-alpine3.24` |
| PostgreSQL and OS | 18.7, Debian 13.8 trixie | 18.7, Alpine 3.24.4 |
| OCI index and local Docker image ID | `sha256:64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328` | `sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71` |
| Linux amd64 platform manifest | `sha256:32f5fdbf4d27ebe0d4552313126a593400f40b21bff207e43617b2305838bce3` | `sha256:68e33adb18d9962952f00d5e3b8644305e10e375f98dd652bf6ee6a1836314ba` |
| Linux amd64 config | `sha256:71351f08f4be0e8675d0c8c35c7613b37a8e247e1a346e87ae06592cfa6e2b63` | `sha256:4ea77c7055dec6a632156aa2cd9f1abaaedeba5f812f104f4e9e1ac37363469b` |
| Created (UTC) | 2026-11-24 04:30:03 | 2026-11-18 21:31:26 |
| Docker-reported size | 168,547,714 bytes | 120,266,224 bytes |
| Official source metadata | `31f4af9d429410ba4ad1f6e394daecd9ae7edfa7`, `18/trixie` | `ac9627dcf544a8454f212a12ddeebfcdc0803d3e`, `18/alpine3.24` |

Registry indexes were captured at 15:12 CET. C1 `18.7-trixie` resolves to the same B0 index, so there is no distinct refresh to scan. C3 is inapplicable because the PostgreSQL project lists 18.7 as the current 18.x minor and the official `18` index is B0. Alpine was selected to compare a materially different supported OS package inventory, libc and server build. The bounded experiment used one alternative variant. B0 reused the local digest. C2 was pulled by digest around 15:27 CET. Official publication metadata, registry indexes, Docker IDs, runtime inspection and Trivy config IDs establish provenance for this comparison. Signature verification was outside this verification. [Docker Official Images metadata](https://raw.githubusercontent.com/docker-library/official-images/master/library/postgres) · [PostgreSQL versioning policy](https://www.postgresql.org/support/versioning/)

## Scanner results

| Scope | CRITICAL | HIGH | MEDIUM | LOW | UNKNOWN | Total | Fix listed / no fix listed | Blocking with fix / without |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Historical B0 | 2 | 98 | 158 | 176 | 16 | 450 | 65 / 385 | 28 / 72 |
| Fresh B0 | 2 | 98 | 158 | 176 | 16 | 450 | 65 / 385 | 28 / 72 |
| B0 Debian packages | 1 | 73 | 127 | 173 | 15 | 389 | 4 / 385 | 2 / 72 |
| C2 Alpine packages | 0 | 14 | 13 | 13 | 0 | 40 | 40 / 0 | 14 / 0 |
| Embedded gosu, each image | 1 | 25 | 31 | 3 | 1 | 61 | 61 / 0 | 26 / 0 |
| C2 total | 1 | 39 | 44 | 16 | 1 | 101 | 101 / 0 | 40 / 0 |
| C2 minus fresh B0 | -1 | -59 | -114 | -160 | -15 | -349 | +36 / -385 | +12 / -72 |

B0 contains 218 unique advisory IDs and 75 affected package identities. C2 contains 87 and 8 respectively. Both scans found an OS package target and one Go binary target. Neither had a direct engine finding. Debian's PostgreSQL packages were inventoried. Alpine's image builds PostgreSQL from source, so APK package matching does not directly cover the server binary. Neither package detection nor a clean engine row establishes full upstream coverage. Check PostgreSQL's own server advisories alongside image scans. [PostgreSQL security advisories](https://www.postgresql.org/support/security/) · [Alpine build recipe](https://github.com/docker-library/postgres/blob/ac9627dcf544a8454f212a12ddeebfcdc0803d3e/18/alpine3.24/Dockerfile)

The historical and fresh B0 instance keys, installed versions, selected severities and fixed versions match. The new report had different target-derived fingerprints for all 450 rows, reference fields for 142, and vendor severity maps for 24. These are reporting or advisory metadata differences on the same image. Both R2 scans used Trivy 0.76.2 and exited 0 with findings. Trivy warned that it selects severities from other vendors for some advisories. B0 and C2 retained every severity, fixed and unfixed, with no inherited ignore file or custom severity override.

## Two historical critical findings

- **CVE-2026-6653, libxml2.** B0 still reports CRITICAL against Debian `2.12.7+dfsg+really2.9.14-2.1+deb13u3`. Debian labels this a minor issue and shows no trixie DSA or fixed build. The version embeds the 2.9.14 lineage. C2 runs Alpine `2.13.9-r2`, beyond the upstream affected interval ending before 2.11.0, and the fresh Alpine scan does not report this CVE. This is a verified correction at the upstream version and installed package level. Both server builds enable libxml2 and accepted a benign SQL/XML parse. That confirms the dependency surface. Exact vulnerable runtime reachability was not established. C2 still has seven HIGH findings affecting its libxml2 package. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2026-6653) · [Upstream issue](https://gitlab.gnome.org/GNOME/libxml2/-/work_items/1058) · [CNA record](https://www.cve.org/CVERecord?id=CVE-2026-6653)
- **CVE-2025-68121, embedded Go TLS.** Both images still report CRITICAL at `/usr/local/bin/gosu`, with stdlib `v1.24.6`. Direct `gosu --version` reports **1.20** in both images, correcting the 1.19 recipe inference in R1. The upstream corrections begin at 1.24.13, 1.25.7 and 1.26.0-rc.3 on the listed branches. Both images still use the helper in the official privilege-drop path. The ordinary startup path offers no established TLS-session-resumption reachability in the helper. Symbol reachability remains unverified and the finding remains blocking. App Go and server-side PostgreSQL TLS tests provide separate evidence. [Go advisory GO-2026-4337](https://pkg.go.dev/vuln/GO-2026-4337) · [gosu project](https://github.com/tianon/gosu/tree/1.20)

## Inventory and differential

The scanner inventoried 148 Debian and 53 Alpine OS packages, plus four package records for the Go target on each. There are 144 Debian-only package names, 49 Alpine-only names and four shared names. B0 uses glibc `2.41-12+deb13u5`, Debian-packaged PostgreSQL `18.7-1.pgdg13+5`, GNU utilities and distro packages for OpenSSL 3.5.9. C2 uses musl `1.2.6-r3`, locally built PostgreSQL 18.7 with XML, OpenSSL and ICU support, BusyBox `1.37.0-r31`, Alpine OpenSSL `3.5.9-r0`, and the newer libxml2 lineage. These are changes in suppliers, build flags and package naming. Cross-distro version strings do not establish which implementations are patched.

The [finding differential](postgresql-candidate-findings.csv) contains 490 rows keyed by advisory, package, scanner ecosystem and target with explicit platform config IDs on both sides. All 61 Go target findings persist. There are 389 Debian-only rows (one verified correction and 388 without individual correction evidence), and 40 candidate-only Alpine rows. Fourteen Alpine HIGH instances come from BusyBox packages (3), OpenSSL ownership split across libcrypto3 and libssl3 (4) and libxml2 (7). The 14 HIGH rows represent ten advisory IDs. Eight also occur in the fresh Debian baseline. Only CVE-2026-140044 (BusyBox) and CVE-2026-86139 (libxml2) are absent from B0 by advisory ID. Candidate-only here means a detection on the candidate ecosystem. It does not establish that the same underlying CVE is new to the project's attack surface. Exact fixed versions are in the differential. A scanner-listed fix still requires an official rebuilt image carrying it. Alpine's policy database reports affected and fixed versions for its own package line. Debian's larger number of unfixed reports also reflects different vendor data and package composition. [Alpine security database](https://secdb.alpinelinux.org/v3.24/main.json)

## UNKNOWN findings

The fresh B0 contains the same 16 UNKNOWN instances reviewed in R1. C2 retains one of those, `CVE-2026-39824`, on gosu's `golang.org/x/sys v0.1.0`. The upstream fixed version is 0.44.0. The advisory describes Windows Unicode conversion, while both evaluated helpers are Linux amd64. Linkage and any alternate use remain unverified. Keep the scanner severity and human review status. [Go vulnerability record](https://vuln.go.dev/ID/GO-2026-5024.json)

| Scope | UNKNOWN instances | Technical review and action |
| --- | ---: | --- |
| B0 dpkg `CVE-2026-91094` | 1 | Package-management path, no established Service Registry path. Newer Debian branches show a fix and trixie has no verified fix. |
| B0 Perl `CVE-2026-40558` | 4 | Four binary packages from the same Perl source. No verified trixie fix or application request path to the utility. |
| B0 libseccomp2 `TEMP-0000000-{402D17,414660,43231F,AE2C66,ED49F3,F88C7E,FCA4C0}` | 7 | Verify actual use of the affected filter-building functionality if it becomes adoption-relevant. Debian unstable lists fixes, with none verified in trixie. |
| B0 libxml2 `CVE-2026-137074`, `CVE-2026-137075`, `CVE-2026-137082` | 3 | SQL/XML is a package consumer. No verified trixie fix. The apparent upstream range discrepancy for 137075 still needs code or vendor confirmation. C2 absence from the scanner is inconclusive for all three. |
| B0 and C2 gosu `CVE-2026-39824` | 1 per image | Windows-specific applicability assessment above. |
| Historical API and migrate `DLA-4792-1`, `DLA-4854-1`, `DLA-4867-1`, `DLA-4845-1` | 4 per image | Debian fixes listed for tzdata and trust roots. Registry uses UTC timestamps and a mounted development CA for DB verification. Other system trust and local-time consumers remain unverified. Both images retained their recorded identities. |

The [R1 advisory matrix](vulnerability-triage.csv) supplies installed versions, individual links, package applicability and evidence limits. All applicable UNKNOWN items remain open for the human decision. API and migrate findings are historical because the authorization covered only comparative PostgreSQL scans.

## Compatibility and operational trade-offs

| Check | B0 | C2 | Observed evidence |
| --- | --- | --- | --- |
| A. Initialization | PASS | PASS | 18.7, fresh official initialization and role bootstrap, healthy DB, working `install`, non-root postgres PID 1 with matching private-key ownership and mode 0600, `/var/lib/postgresql/18/docker`. |
| B. TLS | PASS | PASS | Existing certificate generation and staging, API and migration TLS observed, trusted verify-full succeeds, wrong CA, wrong hostname and plaintext all rejected. |
| C. Roles | PASS | PASS | Bootstrap and migration succeeded, authorized application CRUD succeeded and all eight pre-existing negative privilege checks denied access. |
| D. Migrations | PASS | PASS | Version 1 clean, identical service columns, constraints and indexes, successful ordered startup, repeated startup on the volume, deliberately failed fresh migration left dirty version 1 and blocked API startup. |
| E. API | PASS | PASS | Liveness, readiness, create and lookup, duplicate rejection, same-name cross-environment registration, exact-name filtered deterministic page, status update with explicit null and unchanged owner, hard delete and 404. |
| F. Persistence | PASS | PASS | Normal shutdown preserved the disposable volume and recreation with the same digest retained the row. |
| G. Recovery | PASS | PASS | Database interruption, 200 liveness, 503 readiness and DB-dependent request, recovery without API restart, graceful SIGTERM, session release and closed listener. |
| H. Runtime security | PASS | PASS | Loopback TCP 18080 only, no published DB port, internal backend with expected membership, hardened API and migration containers, checked logs and layers clean of generated test secrets. |

C1 and C3 compatibility are **NOT APPLICABLE** because neither represents a distinct newer or refreshed image. The API remains attached to both networks as approved. This test does not establish total egress isolation or cross-variant PGDATA reuse. Alpine uses musl and a different build and utility environment. Existing initialization, TLS and grants worked without a workaround. Before any future switch, compare extensions, locale and collation behavior, and use a representative backup and logical restore with a rollback plan. Debian trixie has the advantage of preserving the existing distribution and package layout. Alpine's v3.24 main support runs to June 2028, and Debian 13's lifecycle includes LTS into June 2030. Both require watching distro fixes, upstream helper fixes and actual official image rebuilds. PostgreSQL 18 upstream support extends to November 2030. Local image results do not establish future RDS posture. [Alpine release branches](https://www.alpinelinux.org/releases/) · [Debian trixie lifecycle](https://www.debian.org/releases/trixie/) · [PostgreSQL versioning policy](https://www.postgresql.org/support/versioning/)
