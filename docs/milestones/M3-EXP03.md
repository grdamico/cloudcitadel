# M3-EXP03 — Terraform integration

**Phase A APPROVED · Phase B APPROVED AND CLOSED (14/14) · Phase C APPROVED AND CLOSED (26/26) · Phase D APPROVED AND CLOSED · Phase E APPROVED AND CLOSED** · 2026-12-18

## Formal closure

**M3-EXP03 — APPROVED AND COMPLETED** · 2026-12-18

The project owner approved and closed Phases E and F and accepted the [final reconciliation](#phase-f--final-reconciliation). All 52 Terraform criteria and 20 inherited environment override checks passed. Three independent full-network lifecycles verified all 26 managed items, idempotency, restoration and cleanup while preserving the original shared module, security controls and resource limits.

The decision covers the tested experimental baseline only. All [outstanding limitations](#outstanding-risks-and-future-verification) remain open. No production security risk was accepted. Project-wide AWS Emulator adoption remains subject to M3-EXP06. The recommended next milestone is M3-EXP04, which has not started and requires separate authorization.

## Historical execution record

Earlier stop points and open tests describe their phase at the time.

Phase B baseline c0d9d57b63ac80d6fc81a8f6d14578eabc329785 plus the unstaged Phase B files. The owner authorized dependency verification, offline initialization and TF-001 through TF-014 only. The [EXP02 closure](M3-EXP02.md#formal-closure) predates this authorization. No resource lifecycle, apply, real AWS access or subsequent phase was authorized.

## Phase B reproduction

From the repository root, use the approved local Docker engine with the retained EXP02 B2 image, the installed Linux amd64 CLI and license, and the unpacked lab provider cache. Do not run Terraform directly in the fixture. The no-argument runner is the separate EXP02 bootstrap.

```bash
set -euo pipefail
bash scripts/emulator/verify_terraform.sh
scripts/emulator/run.sh --terraform-init
```

The [verifier](../../scripts/emulator/verify_terraform.sh) uses public HTTPS downloads from HashiCorp in a private temporary directory. The [image preparation script](../../scripts/emulator/terraform_image.sh) checks staged bytes against the authenticated pins before packaging. The [Dockerfile](../../scripts/emulator/Dockerfile.terraform) copies the unpacked provider, license files, CLI, reviewed fixture and checks into a derivative of the retained image. The local alias localhost/cloudcitadel-exp02:b2-5e15bdec2015 is checked against the exact B2 ID before use and parent layers are compared after build. Build steps use network none and pull disabled. The [runner](../../scripts/emulator/run.sh) prohibits image pulls at execution.

The [offline supervisor](../../scripts/emulator/terraform_init.py) imports the [existing boundary checks](../../scripts/emulator/phase_c.py) through a new main guard. It starts the approved emulator with telemetry off and a fresh home, verifies its commit and runs the existing signed positive control. It then uses an allowlisted environment with session credentials, configuration and CA, fixed region, disabled metadata and checkpoint checks, no inherited proxies or Terraform arguments. Each session copies only the reviewed [identity fixture](../../tests/infrastructure/emulator/identity/main.tf) and lock into empty tmpfs storage. No host files are mounted.

## Dependency evidence

[HashiCorp's published primary fingerprint](https://www.hashicorp.com/en/trust/security) C874011F0AB405110D02105534365D9472D7468F matched the primary on both valid checksum signatures. The first verification guard stopped on KEYEXPIRED. Inspection traced it to retired subkey B0B441097685B676. The verifier checks the primary and actual VALIDSIG signer for validity and expiry, with bad, expired or revoked signatures fatal. Both releases used valid signing subkey 374EC75B485913604A831CC7C820C6D5CD27AB87. The isolated GnuPG trust database had no owner trust. The independent fingerprint pin establishes the expected key.

| Linux amd64 input | Verified identity |
| --- | --- |
| [Terraform 1.17.2](https://releases.hashicorp.com/terraform/1.17.2/) | ZIP SHA-256 e6f16b2f0b137ee5729caa8c4e79a3bae4ee261acd198a1fcfa8584a6296605b |
| Installed CLI | SHA-256 dbfef0be43ba2117481be510d3b83a2d8cdfa6ae7ec69c5aeb04b3947956ff7e |
| [AWS provider 6.74.0](https://releases.hashicorp.com/terraform-provider-aws/6.74.0/) | ZIP SHA-256 2ede1946c7da024987f949000b07c274f81b387f994ab694f788721f338dd345 |
| Cached executable | SHA-256 61f7c36911b0deb184384413a86dbc80ad610689bb2a98ebb0771bf6a65c42dd |
| Unpacked package | h1:GX7SKlV247NJ8PMuI3qvO//dcXb6UZYTXxJhLB4Yx/g= |
| [Lab lock](../../infra/environments/lab/.terraform.lock.hcl) | SHA-256 e47c027be6f23ffd8d1e5eefe27803eabf8b12028569e92df26bebff2d396912 |
| Emulator v1.0.1285 | Commit 2a20f83e32fec589daf360f3642fca417d01704f from authenticated EXP02 B2 image |
| Retained Phase B image | sha256:ed0bdfcbcc892cb83364d1dcaf264b243aaec1b2bdb641fa3711f21e610c605f |

## Phase B acceptance evidence

All rows passed. Two fresh sessions exited zero. The first build warned about an empty default for the required base argument. The final build used the checked local alias directly and resolved the same parent without that warning.

| Check | Expected and observed result | Classification |
| --- | --- | --- |
| TF-001 | Signed archive matched, installed CLI bytes identical, runtime version 1.17.2 | VERIFIED_STATIC and VERIFIED_LOCAL_RUNTIME |
| TF-002 | Signed provider archive and extracted package matched committed zh and h1 entries | VERIFIED_STATIC |
| TF-003 | Pinned fixture contains only hashicorp/aws 6.74.0, local backend, one STS data source and no managed resources or modules | VERIFIED_STATIC |
| TF-004 | [Mirror configuration](../../tests/infrastructure/emulator/identity/offline.tfrc) selected only the immutable unpacked AWS provider with no direct method. Offline installation succeeded. | VERIFIED_LOCAL_RUNTIME |
| TF-005 | Fresh empty work directory and absent Terraform data directory before initialization. No work state or backups after the read. | VERIFIED_LOCAL_RUNTIME |
| TF-006 | Docker inspection and process checks retained network none, lo only, UID/GID 65532, read-only root, no capabilities, NoNewPrivs, seccomp, no published ports or host mounts, 64 MiB noexec tmpfs, 2 CPUs, 2 GiB memory, zero swap and 128 PIDs | VERIFIED_LOCAL_RUNTIME |
| TF-007 | Independent session CA and hostname verification negotiated TLS 1.3. Signed STS GetCallerIdentity returned HTTP 200 and a consistent identity. | VERIFIED_EMULATOR |
| TF-008 | Offline init with -input=false -lockfile=readonly exited 0 | VERIFIED_LOCAL_RUNTIME |
| TF-009 | Working lock byte-identical to reviewed lock after init and after plan | VERIFIED_LOCAL_RUNTIME |
| TF-010 | Provider directory was a symlink resolving to the read-only mirror on the executable filesystem. Data directory remained noexec. | VERIFIED_LOCAL_RUNTIME |
| TF-011 | validate -json returned valid and exit 0 | VERIFIED_LOCAL_RUNTIME |
| TF-012 | Provider schema loaded, providers exited 0 and runtime selection was exactly hashicorp/aws 6.74.0 | VERIFIED_LOCAL_RUNTIME |
| TF-013 | Data-only plan with parallelism 1 and detailed exit codes completed the aws_caller_identity.session read and exited 0. Session CA and generated credentials supplied, TLS and credential checks enabled. | VERIFIED_EMULATOR |
| TF-014 | STS, EC2 and IAM overrides and global URL pinned to https://127.0.0.1:9297. Only loopback observed before and after the provider read. | VERIFIED_STATIC and VERIFIED_LOCAL_RUNTIME |

## Phase B measurements and cleanup

Final run timings in seconds were init 2.413, validate 4.958, providers 0.805 and data-only plan 8.363. Cgroup peak memory was 1,638,879,232 bytes and CPU usage 23,163,229 microseconds. Sampled tmpfs use reached 28 KiB after commands. This is not a continuous peak measurement. Docker reported 680,436,322 image bytes. No OOM kill. No plan was saved, no apply ran and no resource was created.

Both cleanup traps returned zero. At 13:01:47 UTC independent inspection found zero final image containers and zero matching session or dependency verification directories. The superseded build was removed without pruning. Retain the final image, B2 alias, earlier approved artifacts and build cache. Credentials, trust and state metadata remained ephemeral.

## Phase B limits at closeout

The observed TLS protocol belongs to the Python control. The provider completed a verified HTTPS read without a TLS bypass. Its negotiated protocol and full internal API call trace were not captured. Endpoint confinement rests on reviewed pins and the disconnected namespace. No EC2 or IAM operation, Terraform-specific negative test or resource lifecycle was evaluated. TF-015 onward was NOT_TESTED at Phase B closeout. The two data-only runs do not establish lifecycle repeatability.

All [EXP02 limitations](M3-EXP02.md#formal-closure) remain. Python base-image publisher authenticity is unresolved. No independent AWS Emulator package checksum was established. AWS-equivalent IAM, resource policies and regional or account isolation are UNSUPPORTED assurances. Real AWS enforcement is DEFERRED_REAL_AWS. M2.8 remains blocked, M3.1-F01 remains open, M3.2 retains its scope and ADR-012 through ADR-017 remain Proposed. Stop for owner review.

## Phase C — Single detached Internet Gateway

The owner withdrew the VPC proposal and confirmed the original TF-015–040 scope. The [fixture](../../tests/infrastructure/emulator/internet-gateway/main.tf) manages only `aws_internet_gateway.compatibility`. No attachment, VPC, implicit resource reconciliation, shared module, or mainline resource is in scope. This section supersedes the earlier Phase B execution boundary only for this experiment.

### Reproduce offline

Use the retained Phase B Linux amd64 image above with the default local Docker context and no inherited AWS settings. All Terraform execution runs under the [runner](../../scripts/emulator/run.sh) inside disconnected containers. Never run the fixture directly on the host.

```bash
set -euo pipefail
scripts/emulator/run.sh --terraform-regression
scripts/emulator/run.sh --gateway
scripts/emulator/run.sh --gateway
```

The [gateway layer](../../scripts/emulator/Dockerfile.gateway) inherits the checked Phase B ID via a local alias. The runner compares parent layers, disables build networking and pulls, checks the container entrypoint and retains EXP02 controls. The [supervisor](../../scripts/emulator/terraform_init.py) shares the original offline initialization checks with [the lifecycle runner](../../scripts/emulator/gateway.py). Fixture digest 2d89f650d3008f4fd0068bfc500d26a4044c2419cc255419b49db0c03788d26d is checked before initialization. All executable versions, lock, mirror, session CA, generated credentials, endpoint overrides and validation settings remain as in Phase B.

The resource-free Phase B regression exited zero. STS returned HTTP 200 over TLS 1.3, the offline init and validation completed, the mirror link resolved, the lock stayed unchanged, and the Terraform identity read returned a no-change plan. Peak memory was 1463173120 bytes. Dependency downloads and B1 authentication were not repeated. The first attempted gateway invocation selected the identity entrypoint due to a runner branch error. It created nothing and is excluded from lifecycle results. Corrected the branch and added an explicit gateway entrypoint check.

### Evidence method

The separate EC2 Query reader signs only DescribeInternetGateways using eu-central-1 and API version 2016-11-15. It checks a deterministic synthetic signing vector against a separately constructed canonical request and manual HMAC pads, then verifies XML responses over session-trusted HTTPS on loopback. This is independent of Terraform but shares the emulator and session trust. One pre-existing gateway was present before creation. Require the exact baseline ID set plus the new ID, then the original ID set after destruction. No claim is made about the origin of the baseline gateway.

Directly observed operations were STS GetCallerIdentity and EC2 DescribeInternetGateways. Terraform action summaries and independent observations establish the effects of create, tag update and delete. The provider's exact internal API names, inline tagging method, retries, waiter polling and TLS protocol are not independently traced. Provider debug tracing stayed disabled. No raw state, plan contents, identities or authentication material are recorded.

### Phase C acceptance matrix

Both clean sessions passed all 26 checks. Terraform plan exit 2 denotes a proposed change, 0 denotes no change. Local plan, state and cleanup assertions are VERIFIED_LOCAL_RUNTIME. Independent resource observations are VERIFIED_EMULATOR.

| Check | Expected and observed in each run | Evidence |
| --- | --- | --- |
| TF-015 | Zero fixture-owned gateways, one pre-existing ID | VERIFIED_EMULATOR |
| TF-016 | Initial plan exit 2 | VERIFIED_LOCAL_RUNTIME |
| TF-017 | One create at aws_internet_gateway.compatibility, no drift | VERIFIED_LOCAL_RUNTIME |
| TF-018 | Saved plan SHA-256 unchanged between inspection and application | VERIFIED_LOCAL_RUNTIME |
| TF-019 | Creation apply exit 0 | VERIFIED_EMULATOR |
| TF-020 | Only the expected state address | VERIFIED_LOCAL_RUNTIME |
| TF-021 | API ID matched state, igw-00000000000000089 | VERIFIED_EMULATOR |
| TF-022 | Empty attachment set and exact five initial tags | VERIFIED_EMULATOR |
| TF-023 | Refresh-only plan exit 0 | VERIFIED_LOCAL_RUNTIME |
| TF-024 | Ordinary v1 plan exit 0 | VERIFIED_LOCAL_RUNTIME |
| TF-025 | Original ID still present | VERIFIED_EMULATOR |
| TF-026 | Exactly one additional gateway over the baseline | VERIFIED_EMULATOR |
| TF-027 | Five tags unchanged after refresh | VERIFIED_EMULATOR |
| TF-028 | Only Revision changed from v1 to v2 | VERIFIED_LOCAL_RUNTIME |
| TF-029 | Update plan exit 2 | VERIFIED_LOCAL_RUNTIME |
| TF-030 | One update, no replacement or non-tag mutation | VERIFIED_LOCAL_RUNTIME |
| TF-031 | Update apply exit 0 | VERIFIED_EMULATOR |
| TF-032 | ID preserved in state and API | VERIFIED_EMULATOR |
| TF-033 | Exact v2 tags and empty attachment set confirmed by API | VERIFIED_EMULATOR |
| TF-034 | Ordinary v2 plan exit 0, subsequent API check unchanged | VERIFIED_EMULATOR |
| TF-035 | Destroy plan exit 2 with exactly one delete | VERIFIED_LOCAL_RUNTIME |
| TF-036 | Saved destroy plan apply exit 0 | VERIFIED_EMULATOR |
| TF-037 | Terraform state list empty | VERIFIED_LOCAL_RUNTIME |
| TF-038 | API ID set equaled baseline, managed ID absent | VERIFIED_EMULATOR |
| TF-039 | Second destroy plan exit 0 | VERIFIED_LOCAL_RUNTIME |
| TF-040 | Session containers and staging directories removed | VERIFIED_LOCAL_RUNTIME |

Both runs returned the same generated ID despite fresh workspaces. Treat IDs as session-local. The exact tags were Name=cloudcitadel-exp03-igw, Project=CloudCitadel, Environment=emulator, ManagedBy=Terraform and Revision=v1 then v2. Each session returned HTTP 200 on six independent inventory reads. Baseline ID membership was verified after deletion, without asserting every unrelated resource attribute.

### Resource measurements and cleanup

Stage times include process overhead and plan inspection where applicable. Memory and tmpfs samples are taken every 200 ms, so short spikes can be missed. Session peaks come from memory.peak. CPU includes all container processes.

| Stage | Seconds 1 / 2 | Sampled memory bytes 1 / 2 | Sampled tmpfs KiB 1 / 2 |
| --- | --- | --- | --- |
| Initialization and validation | 9.824 / 7.439 | 1465356288 / 1487392768 | 28 / 28 |
| Create plan | 16.807 / 9.010 | 1464434688 / 1505382400 | 36 / 36 |
| Create apply | 7.924 / 4.579 | 1427492864 / 1524850688 | 40 / 36 |
| Initial state | 6.249 / 3.805 | 1483902976 / 1447788544 | 32 / 32 |
| Refresh only | 11.967 / 6.688 | 1469435904 / 1443291136 | 36 / 36 |
| v1 no-op | 13.531 / 6.791 | 1509076992 / 1580531712 | 36 / 36 |
| Update plan | 11.100 / 9.692 | 1456177152 / 1567846400 | 40 / 36 |
| Update apply | 4.947 / 4.933 | 1463574528 / 1498169344 | 40 / 40 |
| Updated state | 3.630 / 3.976 | 1507434496 / 1546244096 | 36 / 36 |
| v2 no-op | 6.780 / 6.632 | 1589792768 / 1586270208 | 40 / 40 |
| Destroy plan | 11.221 / 11.426 | 1579216896 / 1496821760 | 44 / 40 |
| Destroy apply | 4.902 / 4.854 | 1574694912 / 1569374208 | 44 / 44 |
| Destroy no-op | 4.277 / 4.393 | 1580593152 / 1522864128 | 40 / 40 |

Run 1 peaked at 1590042624 bytes with 146.968041 CPU seconds. Run 2 peaked at 1587318784 bytes with 111.389204 CPU seconds. Both showed zero cgroup OOM and OOM-kill events, no Docker OOM termination, no observed timeouts and exit 0. No timeout or waiter tuning was used. Detached operation did not exercise attachment waiters. Limits remained 2 CPUs, 2 GiB memory, zero swap, 128 PIDs and 64 MiB noexec tmpfs. Docker inspection and live boundary assertions passed in each session.

The gateway image IDs were sha256:a2ba05b170d69570890921ca36871eb913fe3c635b264529112f3028e29d9c91 and sha256:6d1616cf086db15ce33a9ce822a09de8b0335d80a68ba5f4dbfc1ea91753f9b6, each 680443121 Docker-reported bytes. Both used the same Phase B image and gateway source. At 13:40 UTC independent checks counted zero containers for all three image IDs and zero cloudcitadel-session directories. Removed both disposable gateway images by ID, preserving the Phase B image, local alias and caches. Saved plans were unlinked after apply. State, backups, CA and credentials lived only on disposable tmpfs.

### Phase C risk register at closeout

| Risk | Disposition |
| --- | --- |
| Wrong runner branch | Resolved before lifecycle testing. Guard now verifies the entrypoint. |
| Provider or emulator failure | None observed for this fixture. Internal API trace and waiter details remain unknown. No unsupported exception was needed. |
| Authentication, TLS or assertion failure | None observed in eligible runs. Negative tests were NOT_TESTED at Phase C closeout. |
| Resource exhaustion | No observed limit failures. Larger graphs and concurrent provider workloads remain unverified. |
| False security conclusions | EXP02 and Phase B limits remain. Python base-image publisher authenticity is unresolved. AWS-equivalent identity, traffic and regional enforcement cannot be inferred. |
| Network dependencies | VPC defaults, DNS attributes, gateway attachment, route associations and security group reconciliation remain NOT_TESTED. |

Phase C recommendation at closeout: retain the existing review gates. Before authorizing the full module, complete separately approved Terraform failure and repeatability checks and assess VPC default discovery risk. These two runs do not satisfy the later three-session gate. No VPC or full 26-item lifecycle has started. Stop for human review.

## Phase D — Security regression and repeatability

The owner accepted the two Phase C lifecycles and authorized TF-041 through TF-052 only. Neither historical run counts toward TF-051. The earlier acceptance rows remain the historical B and C evidence. The following results were collected on 2026-12-18 UTC.

### Scope and reproduction

Use the local default Docker engine with the exact retained Phase B image. Each run verifies Linux amd64 and image ID sha256:ed0bdfcbcc892cb83364d1dcaf264b243aaec1b2bdb641fa3711f21e610c605f before reuse, checks its local alias and parent layers and uses no pulls. The unchanged lock and detached gateway fixture matched their Phase B and C SHA-256 values above. Terraform 1.17.2, AWS provider 6.74.0, AWS Emulator 1.0.1285, eu-central-1 and parallelism 1 remain pinned. Use an AWS-free shell without Terraform overrides. Stop on any unexpected exit or boundary failure.

```bash
set -euo pipefail
bash scripts/emulator/check_overrides.sh
scripts/emulator/run.sh --terraform-negative
scripts/emulator/run.sh --terraform-timeout
scripts/emulator/run.sh --terraform-interrupt
for session in 1 2 3; do
    scripts/emulator/run.sh --gateway
done
```

[Runner](../../scripts/emulator/run.sh) and [host checks](../../scripts/emulator/check_overrides.sh) reject inherited settings by name before Docker access. The host checks run under env -i with a restricted PATH and only synthetic values. The [gateway image](../../scripts/emulator/Dockerfile.gateway) adds [failure cases](../../scripts/emulator/negative.py) to the [gateway harness](../../scripts/emulator/gateway.py). These exercise the same preflight as the real fixture, with a final exact fixture hash gate. [Initialization](../../scripts/emulator/terraform_init.py) enforces fresh state and supervises the local child. The negative-only workspace adds a disposable provider override limiting retries to one after initialization. This preserves validation and TLS. A positive control plan must first exit 2 with exactly one proposed addition. No negative session applies a plan. The override is absent in all TF-051 runs.

### TF-041 through TF-050 — PASS

Every row below passed. Exit is the observed child status. A dash means the actual preflight raised the expected reason in-process before Terraform could execute. The negative harness must match the specific error and exit 0. Cleanup codes H, N, T and I refer to the successful cleanup checks immediately below. All rows are VERIFIED_LOCAL_RUNTIME except the emulator authentication rejections marked VERIFIED_EMULATOR.

| Test | Precondition and injection | Expected failure class | Observed evidence | Exit | Cleanup |
| --- | --- | --- | --- | --- | --- |
| TF-041 | Isolated init, only mirror path absent | Offline dependency lookup | Cannot search, no such file or directory | 1 | N |
| TF-042 | Isolated init, inert invalid provider bytes in separate tmpfs mirror, original lock copied unchanged | Integrity | Package did not match any locked checksum | 1 | N |
| TF-043 | Substitute test/unapproved provider in disposable candidate | Configuration | Provider guard rejected before init | — | N |
| TF-044 | Replace local backend type with remote in disposable candidate | Backend policy | Backend guard rejected before init | — | N |
| TF-045 | Remove STS endpoint | Missing endpoint | Endpoint guard rejected before init | — | N |
| TF-045 | Substitute loopback port 9999 | Unexpected endpoint | Endpoint guard rejected before init | — | N |
| TF-046 | Active credentials, previous local session CA | TLS trust | Certificate signed by unknown authority | 1 | N |
| TF-047 | Change final access key character | Authentication | InvalidClientTokenId, VERIFIED_EMULATOR | 1 | N |
| TF-047 | Change final secret character | Authentication | SignatureDoesNotMatch, VERIFIED_EMULATOR | 1 | N |
| TF-047 | Previous terminated session credentials, current CA | Stale identity | InvalidClientTokenId, VERIFIED_EMULATOR | 1 | N |
| TF-047 | Inject inherited AWS access key, secret and token separately | Credential chain | Each rejected by host AWS guard | 1 each | H |
| TF-047 | Inject profile and default profile separately | Profile discovery | Both rejected by host AWS guard | 1 each | H |
| TF-047 | Container full/relative URI, web identity, role, config, credential file or metadata setting | Discovery override | All seven rejected by host AWS guard | 1 each | H |
| TF-045 | Inherited AWS endpoint override | Endpoint override | Host AWS guard rejected | 1 | H |
| TF-044 | Inject CLI args, init args, CLI config, data directory, plugin cache, variable or workspace | Terraform override | All seven rejected by host Terraform guard | 1 each | H |
| TF-048 | Pause emulator, observe established loopback connection during plan, kill emulator and verify signal exit | Controlled lifecycle transport loss | Connection reset by peer | 1 | N |
| TF-048 | Launch another plan with endpoint down and local session inputs still present | Unavailable service | Connection refused | 1 | N |
| TF-049 | Place unrelated synthetic state in work directory | Stale state | Fresh-session guard rejected before init | — | N |
| TF-050 | Pause emulator during plan, enforce 250 ms deadline after observed connection | Bounded timeout | TimeoutExpired, process group killed and child reaped | −9 (SIGKILL) | T |
| TF-050 | Interrupt Terraform during pending connection, resume emulator | Cancellation | Interrupt and canceled diagnostics | 1 | I |

H removed its temporary tool directory. N (negative), T (timeout) and I (interrupt) each exited 0 with Docker OOM false and zero cgroup OOM events. Each session removed its own container, checked its ID was absent and removed its staging directory. State and credential material lived only in nonpersistent tmpfs. For stale tests only, a prior emulator's generated credentials and CA were held temporarily inside N, verified distinct from the current files, then removed. The immutable mirror and original lock were never edited.

N, T and I ran for 46.064, 22.887 and 21.129 seconds respectively. Cgroup peaks were 1529786368, 1508933632 and 1606057984 bytes. Before and after the cases, the live namespace had loopback only. No fallback destination was reachable. No external service was probed. TF-048 and TF-050 exercised the planning step of the real gateway lifecycle, with no mid-apply recovery claim.

### Diagnostic attempts excluded from acceptance

The first bad-trust plan exceeded 90 seconds under normal retries. Its wrapper exited 1 without a certificate diagnosis. The next attempt with bounded retries produced the required TLS error, but SIGTERM followed by resume allowed a pending plan to finish with exit 2. That was inconclusive for abrupt service loss. Neither attempt counted. Both containers were cleaned up without OOM. The accepted test required confirmed SIGKILL of the paused emulator while the provider had an established loopback connection. A reset during the active plan and refusal on the subsequent plan were independently required. Normal graceful shutdown and original retry settings remained in the repeatability sessions.

### TF-051 and TF-052 — PASS

Three sequential, independent sessions followed successful negative checks. Each created a disposable container, new emulator process, private home, generated credentials and CA, empty Terraform data and work directories and ephemeral local state. No prior state or trust was mounted or shared. The three builds shared platform manifest sha256:f20fd7492f8fef55b45d1cf94dfe18460ac60c1e236fa27c1006682248676f6d. Each used the original retry behavior with no failure overrides.

| Observation | Session 1 | Session 2 | Session 3 |
| --- | ---: | ---: | ---: |
| TF-051 full lifecycle | PASS | PASS | PASS |
| TF-052 limits | PASS | PASS | PASS |
| Container supervisor duration, seconds | 89.063 | 87.608 | 88.786 |
| Cgroup peak memory, bytes | 1520463872 | 1576038400 | 1543909376 |
| Cgroup CPU time, seconds | 116.481542 | 114.598291 | 116.847741 |
| Highest sampled tmpfs use, KiB | 44 | 44 | 44 |
| Independent EC2 reads with HTTP 200 | 6 | 6 | 6 |
| Original / created population / final population | 1 / 2 / 1 | 1 / 2 / 1 | 1 / 2 / 1 |
| Refresh, v1, v2 and repeated destroy plan exits | 0/0/0/0 | 0/0/0/0 | 0/0/0/0 |
| Unexpected drift / replacements | 0 / 0 | 0 / 0 | 0 / 0 |
| Timeout / OOM events | 0 / 0 | 0 / 0 | 0 / 0 |
| Experiment gateways / managed addresses remaining | 0 / 0 | 0 / 0 | 0 / 0 |
| Container exit / cleanup | 0 / PASS | 0 / PASS | 0 / PASS |

Duration is wall time from supervisor start through emulator shutdown, excluding Docker preparation and host cleanup. Tmpfs sampling every 200 ms during measured stages can miss brief peaks. Cgroup CPU includes all processes. Performance differences did not change acceptance.

**Regression.** Each session passed offline mirror installation, unchanged lock checks, provider schema and version checks, TLS and authenticated STS control, and the original TF-015–040 sequence. Each reviewed saved plan contained a single action with unchanged digest at apply time. All three returned the same session-local ID igw-00000000000000089. Each independently verified the empty attachment set, five exact tags, in-place Revision update, and baseline ID set after destruction. Only ID membership was compared for unrelated resources. ID repetition is not a uniqueness guarantee. The Terraform identity-only B fixture and publisher downloads were not repeated as standalone tests.

**Classification.** TF-051 combines VERIFIED_LOCAL_RUNTIME for local state, lifecycle supervision and cleanup with VERIFIED_EMULATOR for gateway observations. TF-052 is VERIFIED_LOCAL_RUNTIME. Runtime controls remained Docker network none, loopback only, UID/GID 65532, read-only root, all capabilities dropped, no-new-privileges, no host mounts, no Docker socket or published ports, 2 CPUs, 2 GiB memory, zero swap, 128 PIDs and 64 MiB noexec tmpfs. No limit changes or validation bypasses.

**Cleanup.** At 10:50 UTC on 2026-12-18 all eight Phase D image IDs had zero remaining containers. No cloudcitadel-session staging directories remained. Both diagnostic attempts, three accepted failure sessions and three qualifying sessions had their disposable images removed by ID without global pruning. The approved Phase B image was independently confirmed afterward. Build cache and approved local aliases remain. No raw Terraform state, saved plans, credentials, private keys or provider traces were archived.

### Updated risk register and Definition of Done

| Requirement or risk | Disposition |
| --- | --- |
| Phase A design, B TF-001–014, C TF-015–040 | Approved. B and C closed. |
| Phase D TF-041–050 | PASS for the documented controlled failures. Retry timing under normal defaults can mask a TLS reason. A graceful stop may drain a request. Neither observation proves a fallback. |
| Phase D TF-051–052 | PASS for three new detached gateway lifecycles under the original limits. Phase D subsequently approved below. |
| Phase E shared network acceptance | NOT_TESTED. The [approved EXP03 roadmap](M3-EXP01.md#evidence-and-roadmap) requires the unchanged 26-item module and three clean full-module runs. Separate authorization required. |
| VPC defaults, DNS attributes, default security group reconciliation, gateway attachment and detachment, full-network capacity | NOT_TESTED. No inference from detached gateway evidence. |
| Base image and cloud security | Python base-image publisher authenticity remains unresolved. AWS-equivalent IAM, resource policies and regional isolation remain UNSUPPORTED assurances. Real AWS network enforcement is DEFERRED_REAL_AWS. |
| Phase F reconciliation and final closure | Pending. TF-001 through TF-052 have scoped evidence. The full milestone is not ready for closure under the existing roadmap. |

Phase D changed README.md, this report and scripts/emulator/{Dockerfile.gateway,run.sh,gateway.py,terraform_init.py}, and added scripts/emulator/{negative.py,check_overrides.sh}. Earlier unstaged work remains. The approved fixture, application, shared module, lock and mainline roadmap are unchanged. M2.8 remains blocked, M3.1-F01 open, and ADR-012–017 Proposed. No paid services, real AWS operations or subsequent experiments authorized. Stop for human review.

## Phase E — Network lifecycle

**M3-EXP03 PHASE D — APPROVED AND CLOSED** · Owner accepted TF-001–052 within their existing classifications, including 20 override rejections, cleanup and three detached gateway sessions. Failure injection during apply remains NOT_TESTED. The historical stop points above describe prior authorizations.

The owner authorized E1 as a prerequisite to E2 within Phase E. E1 adds no substitute for the [three full runs](M3-EXP01.md#evidence-and-roadmap). No TF IDs changed. E2 was gated on E1 success. Phase F requires separate approval.

### Reproduction and isolation

2026-12-18 UTC, c0d9d57 plus unstaged experiment files. Use the retained Phase B image and local alias from Phase C. Run from repository root with no inherited AWS or Terraform settings. Stop on any failure and review the E1 evidence before E2.

```bash
set -e
docker image inspect --format '{{.Id}} {{.Os}}/{{.Architecture}}' sha256:ed0bdfcbcc892cb83364d1dcaf264b243aaec1b2bdb641fa3711f21e610c605f
sha256sum infra/environments/lab/.terraform.lock.hcl tests/infrastructure/emulator/{vpc,network}/main.tf
cat infra/modules/network/*.tf | sha256sum
bash scripts/emulator/check_overrides.sh
scripts/emulator/run.sh --terraform-regression
scripts/emulator/run.sh --vpc
```

After E1 passes, run `scripts/emulator/run.sh --network` once per fresh session. Review each result before repeating. The runner reports each image ID. Check `docker ps -aq --filter ancestor=IMAGE_ID` and remove only the disposable child with `docker image rm --no-prune IMAGE_ID`. Retain the Phase B parent.

VERIFIED_LOCAL_RUNTIME. The approved linux/amd64 image ID matched. Terraform 1.17.2, AWS provider 6.74.0, Emulator v1.0.1285, eu-central-1 and parallelism 1 remained fixed. All 20 host override cases rejected with exit 1. The offline regression exited 0 with TLS 1.3, STS 200, read-only lock, immutable mirror link, successful schema validation and data-only plan. Each run inspected Docker controls before startup and checked loopback confinement, session credentials and CA trust. The TF-052 limits and restrictions above apply unchanged. No real service probes or paid infrastructure. No new fault injection.

### E1 — PASS

[One-resource root](../../tests/infrastructure/emulator/vpc/main.tf) · [Independent verification](../../scripts/emulator/vpc.py). VERIFIED_STATIC against ADR-002, lab inputs and the shared VPC declaration. Root SHA-256 `4bc01aedc171b92bba093835c2eaebd7410301c025f6d2523266c495b91b71d7`.

VERIFIED_EMULATOR. Signed EC2 queries returned HTTP 200. One baseline object per family became two after create, remained two after update and returned to the original one after destroy. Baseline attributes compared equal. Only aws_vpc.compatibility was in Terraform state.

| Object | Independent observations before and after the tag change |
| --- | --- |
| vpc-00000000000000099 | Available, 10.50.0.0/22, default tenancy, both DNS attributes true, exact five tags including Revision v1 then v2. Region confirmed in configuration and request signing only. |
| sg-0000000000000009e | Default group for this VPC, all protocols from itself, all protocols outbound to 0.0.0.0/0. E1 left these rules untouched. |
| rtb-0000000000000009c | Main association, active local 10.50.0.0/22 route. |
| acl-0000000000000009b | Default ACL, both directions IPv4 all protocols, rule 100 allow and 32767 deny for 0.0.0.0/0. |

All three implicit IDs agreed with provider discovery. VERIFIED_LOCAL_RUNTIME. Create, in-place update and delete plans exited 2 with exactly one expected action each. Saved-plan applies exited 0. Refresh-only, both ordinary no-change plans and repeat destroy exited 0. Empty final state and unchanged lock. Session exit 0.

### E2 — Full shared module

[Offline root](../../tests/infrastructure/emulator/network/main.tf) · [Plan and API checks](../../scripts/emulator/network.py). VERIFIED_STATIC. Compared the lab inputs, ADR-001–011, existing mock tests and scripts/check-lab-inventory.py. Module files copied individually with unchanged contents into a disposable sibling directory. The lab root is never executed. Root digest `d09cc71006984479e268304e4e4e8f879ada9b2c91b3e2126ffeb5e37bd95e1d`, concatenated module digest `54642fdf8af9c60601d6dc44f89406a298a7d54d5b0e32dcfe1526a729819a59`. No changes to tests or Checkov deferrals (three group attachments and flow logs). No new mock or Checkov run claimed.

#### Diagnostic sessions excluded from repeatability

Two packaging attempts exited 1 in the copy step before Terraform. Both reported Python Error without detail. Directory permissions were suspected, not established. Peaks 681246720 and 400883712 bytes, CPU 1.804 and 1.845 s. Copying individual files and verifying their digest resolved the harness issue.

Two subsequent sessions passed 26-address create, apply and independent verification. Both stopped with wrapper exit 1 at the initial refresh-only plan (Terraform exit 2). Peaks 1700294656 and 1540313088 bytes, CPU 45.321 and 49.936 s, sampled tmpfs up to 104 and 112 KiB. These were partial runs with disposable container cleanup only. FAILED initial harness assertion. E2 requires a refresh followed by no changes. The first harness incorrectly required an already converged state before recording the refresh.

Sanitized plan inspection showed six state fields on five resources. The public route table acquired the separately declared IPv4 default route. The three dedicated groups acquired their four separately declared permission sets. Default group tags normalized from null to an empty map. Independent queries had already confirmed those relationships. The revised check requires exactly these differences including peer IDs, ports, descriptions and gateway target, and zero managed actions before applying the saved refresh-only plan. A second refresh and ordinary plan must then both exit 0. No ignored fields in the module, no targeted apply, no security rule exceptions. This is a distinction between provider state snapshots and live configuration. The observations do not establish an emulator or provider defect.

#### Compatibility and inventory

VERIFIED_LOCAL_RUNTIME for saved plans, state and CLI exits. VERIFIED_EMULATOR for independent configuration observations. The checks compare exact addresses in the reviewed plan and state, then compare signed EC2 responses to fixture expectations and state identifiers. Counts are deltas from baseline. Default group adoption contributes one Terraform address even though the VPC supplies the object.

| Family | Expected managed | Observed managed | Independent checks at creation, update and restoration |
| --- | ---: | ---: | --- |
| VPC | 1 | 1 | Available, default tenancy, both DNS attributes enabled, 10.50.0.0/22, one implicit default ACL |
| Subnets | 6 | 6 | Unique IDs within the VPC, automatic public addressing false. In eu-central-1a and eu-central-1b respectively use third octets 0 and 1, with disjoint /26s at offsets 0 public, 64 private-app and 128 isolated-db |
| Internet Gateway | 1 | 1 | One attachment to this VPC, available. Final inventory excludes the gateway and attachment. The intermediate detached state was not separately sampled |
| Tier route tables | 3 | 3 | Three dedicated plus one implicit main, all with active local /22 |
| IPv4 public route | 1 | 1 | Public 0.0.0.0/0 targets that gateway. No extra routes on main or private tables |
| Associations | 6 | 6 | Two explicit subnet associations per tier matched by subnet, table and association ID |
| Adopted default group | 1 | 1 | VPC default ID, group name default, empty ingress and egress |
| Dedicated groups | 3 | 3 | cloudcitadel-sg-alb, cloudcitadel-sg-app and cloudcitadel-sg-db in this VPC |
| Standalone ingress | 2 | 2 | TCP 18080 from ALB to app and TCP 5432 from app to DB. No listener ingress |
| Standalone egress | 2 | 2 | Matching destinations only. No CIDR, prefix list or unrestricted egress |
| Total | 26 | 26 | No extra managed resources |

The rule inventory and group permissions agreed on both ports, protocol and referenced IDs. Exact rule descriptions and tags matched the module contracts. E1 captured initial defaults in a different session. E2 confirmed the adopted ID and final rules without observing each revoke call. All assertions concern configuration. No packet forwarding, filtering, availability or isolation was tested.

Initial inventory in order VPC / groups / tables / ACL / subnets / gateways / standalone rules was 1 / 1 / 1 / 1 / 3 / 2 / 4. After create, update and restore it was 2 / 5 / 5 / 2 / 9 / 3 / 8. Baseline comparisons include attributes and disregard XML sibling order. Final checks require an exact return to baseline and empty managed state.

The create, add Revision=v2, remove Revision and destroy plans each exit 2. Reviewed updates change only tags on 18 resources, leaving eight unchanged. The applies exit 0. State IDs remain stable through restoration. No-change plans must exit 0 after initial refresh, update, restoration and destruction.

### Measurements and repeatability

VERIFIED_LOCAL_RUNTIME. Three new independent E2 sessions after E1, each with a fresh process, credentials, trust, work directory and state. No detached gateway or diagnostic sessions counted. Each E2 run passed the exact inventory, six-field refresh reconciliation, subsequent no-change gates, tag round trip, independent discovery, destruction and cleanup described above.

| Metric | E1 | E2 run 1 | E2 run 2 | E2 run 3 |
| --- | ---: | ---: | ---: | ---: |
| Result | PASS | PASS | PASS | PASS |
| Session seconds | 93.185 | 138.281 | 136.138 | 137.907 |
| Cgroup peak bytes | 1681612800 | 1595949056 | 1570447360 | 1602908160 |
| CPU seconds | 120.468 | 178.512 | 176.161 | 178.738 |
| Maximum sampled tmpfs KiB | 48 | 168 | 168 | 168 |
| Timeout / OOM / unexpected replacement | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 |
| Residual resources / managed state entries | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 |

Each stage cell gives elapsed seconds / maximum sampled cgroup MiB rounded to nearest MiB. Sampling every 200 ms may miss short peaks. Session time includes supervision and excludes Docker preparation and removal. Plan stages include JSON review, state measures Terraform show, and E2 refresh includes the reviewed state apply and second refresh. Individual SDK retries and waiter polls were not exposed in sanitized output. No timeout or OOM occurred even in the diagnostic sessions.

| Stage | E1 | E2 run 1 | E2 run 2 | E2 run 3 |
| --- | ---: | ---: | ---: | ---: |
| baseline | 0.188 / 615 | 0.286 / 645 | 0.25 / 627 | 0.313 / 662 |
| initialize | 8.57 / 1425 | 8.37 / 1403 | 7.39 / 1403 | 8.025 / 1501 |
| create-plan | 10.477 / 1531 | 11.395 / 1420 | 10.403 / 1435 | 9.783 / 1442 |
| create-apply | 4.737 / 1592 | 6.05 / 1439 | 6.075 / 1439 | 7.074 / 1475 |
| state | 3.476 / 1603 | 3.224 / 1513 | 3.173 / 1440 | 2.896 / 1459 |
| discovery | 0.313 / 1147 | 0.404 / 1072 | 0.434 / 984 | 0.409 / 988 |
| refresh | 7.384 / 1557 | 21.824 / 1505 | 21.3 / 1481 | 22.351 / 1498 |
| v1-idempotency | 7.332 / 1560 | 7.549 / 1498 | 7.785 / 1443 | 7.296 / 1414 |
| update-plan | 9.237 / 1585 | 9.615 / 1499 | 10.488 / 1429 | 10.202 / 1451 |
| update-apply | 5.114 / 1591 | 5.428 / 1494 | 5.261 / 1428 | 4.669 / 1458 |
| state | 3.102 / 1547 | 2.914 / 1454 | 2.748 / 1438 | 3.134 / 1488 |
| discovery | 0.296 / 1088 | 0.392 / 995 | 0.36 / 969 | 0.295 / 1008 |
| v2-idempotency | 6.655 / 1564 | 7.783 / 1501 | 7.897 / 1492 | 7.921 / 1458 |
| restore update-plan | — | 9.759 / 1480 | 9.58 / 1495 | 10.222 / 1455 |
| restore update-apply | — | 5.241 / 1516 | 5.481 / 1463 | 5.015 / 1453 |
| restore state | — | 3.125 / 1453 | 2.706 / 1462 | 2.757 / 1495 |
| restore discovery | — | 0.325 / 984 | 0.426 / 995 | 0.252 / 1021 |
| restore v1-idempotency | — | 6.894 / 1495 | 7.621 / 1480 | 8.055 / 1466 |
| delete-plan | 12.46 / 1551 | 12.369 / 1514 | 11.966 / 1468 | 12.338 / 1472 |
| delete-apply | 5.017 / 1578 | 5.744 / 1520 | 5.742 / 1461 | 5.514 / 1453 |
| destroy-idempotency | 4.87 / 1528 | 4.761 / 1490 | 4.395 / 1494 | 4.745 / 1527 |

### Cleanup, risks and disposition

The wrapper removed containers and staging directories on both failure and success. Docker reported no remaining containers for the eight child images (6146b5f4478e, 74c97825c865, 0108f0489df0, e62f4fece807, 2d986b8d2834, e4292c2fe632, fd470522649d, 846287314ad9). Removed those untagged children with --no-prune. The approved parent remained unchanged. No session directories remained. Plans, credentials, trust keys and state stayed in disposable memory. No raw traces retained.

| Acceptance or risk | Disposition |
| --- | --- |
| E1 VPC and implicit discovery | PASS within the tested fixture |
| E2 unchanged network, 26 managed items, independent verification, refresh, updates, restoration, destroy, repeatability | PASS 3/3. Timing and memory varied without semantic differences. Capacity evidence applies only at parallelism 1 with the tested versions and limits |
| Dependency provenance | Python base-image cryptographic publisher authenticity remains unresolved. No independent emulator package checksum established |
| Assurance limits | AWS-equivalent IAM, resource policies and regional isolation remain UNSUPPORTED assurances. Real traffic, Security Group enforcement and connectivity are DEFERRED_REAL_AWS. No production readiness claim |
| Failure recovery | Mid-apply interruption remains NOT_TESTED. Earlier Phase D planning evidence stands |
| Governance | M2.8 blocked, M3.1-F01 open, M3.2 unchanged, ADR-012–017 Proposed. Existing Checkov deferrals remain |

Phase E updates README.md, this report, scripts/emulator/run.sh, Dockerfile.gateway and gateway.py. It adds scripts/emulator/vpc.py and network.py and the two emulator-only roots. Earlier unstaged files remain. No changes to application, lab, lock, shared module or ADRs. Shell syntax, Python parsing, local link paths and Git whitespace checks passed.

At submission, Phase E awaited review and Phase F had not started. At that point Phase F still required authorization to reconcile the full evidence and limitations against the roadmap and Definition of Done, assess adoption and remaining risks, and present a closure decision for human review.

## Phase F — Final reconciliation

**M3-EXP03 PHASE E — APPROVED AND CLOSED** · 2026-12-18. The owner accepted the single-VPC evidence, all 26 managed items in three clean network sessions, independent topology and rule checks, identity preservation, tag restoration, idempotency, destruction, cleanup and unchanged limits. This supersedes the earlier phase gates for reconciliation only.

**GO for M3-EXP03.** The [approved EXP03 gate](M3-EXP01.md#evidence-and-roadmap) is satisfied. No mandatory experimental criterion remains open. This recommendation covers this toolchain and shared module only. It grants no risk exception, cloud authorization or project-wide adoption. The owner accepted this recommendation on 2026-12-18.

### Acceptance traceability and Definition of Done

The following index and the linked per-ID tables form one matrix. Each underlying row inherits its baseline, final status and scope limit here. Its requirement, measured result and classification remain in the original row. Repeated IDs in D are subcases. A, E and F use their existing phase identifiers. The repository records Phase A approval and its requirements through subsequent tables and the roadmap, without a separate numbered Phase A checklist.

| ID | Requirement and evidence | Execution baseline | Classification | Final status and limit |
| --- | --- | --- | --- | --- |
| A | Separate root, compatible pins, smallest detached resource, isolated state, reviewed plans and independent checks. [Design implementation](#phase-b-reproduction) and [fixture](#phase-c--single-detached-internet-gateway) | Owner-approved design after [EXP02](M3-EXP02.md#formal-closure) | VERIFIED_STATIC | APPROVED. Design alone supplies no runtime proof |
| B TF-001–014 | [Dependency, boundary, offline init, schema, TLS and authenticated STS rows](#phase-b-acceptance-evidence) | Identity root, two sessions, B2 parent | VERIFIED_STATIC, VERIFIED_LOCAL_RUNTIME, VERIFIED_EMULATOR per row | PASS 14/14. Identity read only |
| C TF-015–040 | [Plan integrity, creation, discovery, refresh, update, no-op, destroy and cleanup rows](#phase-c-acceptance-matrix) | Retained B image, detached fixture twice | VERIFIED_LOCAL_RUNTIME and VERIFIED_EMULATOR per row | PASS 26/26. No attachment in C |
| D TF-041–050 | [Dependency, override, authentication, transport, state and cancellation cases](#tf-041-through-tf-050--pass) | Host guards and isolated N/T/I sessions, negative-only retry setting | VERIFIED_LOCAL_RUNTIME except marked VERIFIED_EMULATOR cases | PASS 10/10 including 20 host rejections. Loss and interruption during plan only |
| D TF-051 | [Three fresh full gateway runs](#tf-051-and-tf-052--pass) | B image, original retry settings, no C runs counted | VERIFIED_LOCAL_RUNTIME and VERIFIED_EMULATOR | PASS 3/3 detached only |
| D TF-052 | [Limits and cleanup](#tf-051-and-tf-052--pass) | Same three D runs | VERIFIED_LOCAL_RUNTIME | PASS within recorded ceilings |
| E1 | [VPC, DNS, defaults, in-place update, idempotency and destruction](#e1--pass) | One managed VPC, new B-derived session | VERIFIED_STATIC, VERIFIED_LOCAL_RUNTIME and VERIFIED_EMULATOR | PASS. Defaults observed without reconciliation in E1 |
| E2 | [Exact inventory, topology, adoption and permissions](#compatibility-and-inventory), [refresh](#refresh-reconciliation), [three runs](#measurements-and-repeatability) | Unchanged shared module, three independent B-derived sessions after E1 | VERIFIED_LOCAL_RUNTIME and VERIFIED_EMULATOR | PASS 3/3. Configuration evidence only |
| F | Cross-check acceptance, provenance, resource matrix, diagnostics, measurements, risks, architecture, governance and [repository integrity](#repository-review-and-reproduction) | c0d9d57 plus working tree, retained local images, earlier sanitized records | VERIFIED_STATIC and VERIFIED_LOCAL_RUNTIME for local checks | PASS. No lifecycle rerun or new cloud evidence |

### Consolidated artifact baseline

The [dependency table](#dependency-evidence) is the authoritative list of CLI, provider, lock and derivative hashes for this matrix. Linux amd64, Terraform 1.17.2, AWS provider 6.74.0, AWS Emulator v1.0.1285, eu-central-1 and parallelism 1. No dependency substitution.

| Artifact | Trust and reconciliation |
| --- | --- |
| HashiCorp CLI and provider | Phase B authenticated signed release checksums with the pinned primary fingerprint and checked extracted bytes. F rehashed both local executables, both licenses and the committed lock against terraform_image.sh. Matched. No new downloads or signature claims |
| Immutable unpacked mirror | /opt/provider-mirror/registry.terraform.io/hashicorp/aws/6.74.0/linux_amd64. Only allowed installation method, hash-locked package, read-only executable filesystem, noexec work data. TF-004, 008–010 and 041–042 |
| Emulator Debian 1.0.1285-1 | [EXP02](M3-EXP02.md) verified publisher signature. SHA-256 af75aea3be35ff8ea297215638c5abbbf6dfd3f1a387a33934ddfa9457f00db3 pins those authenticated bytes. Independent checksum comparison NOT_TESTED. Runtime commit in dependency table |
| Python 3.13.18 slim Bookworm | Linux amd64 manifest sha256:1284ed9f6807edb3fb05db99bce501971395b964ea445bc6d19d4eb5712ffeb6. Version observed at bootstrap. Digest pin and provenance metadata leave cryptographic publisher authenticity unresolved |
| Local images | Docker inspection reconfirmed linux/amd64 EXP02 B2 sha256:5e15bdec2015fb13495b9385ff029dddee4e6fefe9bc1d6973803c79699d0e82 and Phase B sha256:ed0bdfcbcc892cb83364d1dcaf264b243aaec1b2bdb641fa3711f21e610c605f. Local content identities confer no additional publisher trust |

### Final resource compatibility matrix

Read with the [independent inventory](#compatibility-and-inventory). All rows passed three times. For every row, lifecycle actions, state and no-op plans are VERIFIED_LOCAL_RUNTIME. Signed EC2 observations are VERIFIED_EMULATOR. Every row converged to no changes after refresh, update and restoration. Destroy removed every managed address and all additions to the seven inventories. A tag round trip means add Revision=v2 and restore the original tags with the same IDs. No other update type is inferred.

| Family | Expected / observed | Apply and independent discovery | First refresh | Modification | Destruction and fidelity limit |
| --- | ---: | --- | --- | --- | --- |
| VPC | 1 / 1 | Created, CIDR, DNS and tenancy verified | Stable | Tag round trip | Absent. No region equivalence |
| Subnets | 6 / 6 | Created, unique IDs, zones, tier CIDRs, no public IP assignment | Stable | Tag round trip | Absent. No zone availability claim |
| Internet Gateway | 1 / 1 | Created and attached to matching VPC | Stable | Tag round trip | Gateway and attachment absent. Intermediate detach unseen |
| Tier route tables | 3 / 3 | Created, distinct from main, local routes checked | Public route recorded | Tag round trip | Absent. No forwarding test |
| Public route | 1 / 1 | Created, sole external target verified in table | Standalone address stable | No direct change | Parent table absent. No connectivity test |
| Associations | 6 / 6 | Created, subnet and tier IDs matched | Stable | No direct change | Tables and links absent. Reassociation untested |
| Default group | 1 / 1 | Adopted implicit ID, empty both ways | Empty tags normalized | No direct change | State released and VPC gone. No standalone group deletion claim |
| Dedicated groups | 3 / 3 | Created, names and membership checked | Four permissions recorded | Tag round trip | Absent. No effective filtering test |
| Ingress rules | 2 / 2 | Created, exact source references, ports and descriptions | Standalone addresses stable | Tag round trip | Absent. No packet test |
| Egress rules | 2 / 2 | Created, exact destination references, ports and descriptions | Standalone addresses stable | Tag round trip | Absent. No packet test |

### Refresh reconciliation

The [four failed attempts](#diagnostic-sessions-excluded-from-repeatability) remain FAILED and excluded. Two stopped during packaging. Two stopped on initial refresh exit 2. Detailed field evidence comes from the diagnostic replay. The assertion incorrectly treated a pre-refresh parent snapshot as complete. The [harness](../../scripts/emulator/network.py) now checks the entire expected difference set and rejects managed actions before applying the checksum-reviewed state-only plan.

| module.network resource | Attribute | Initial state → refreshed value | Expected and independently observed |
| --- | --- | --- | --- |
| aws_default_security_group.this | tags | null → empty map | No tags configured. API confirmed default identity and empty permissions. Tag normalization verified in plan JSON only |
| aws_route_table.tier[public] | route | Empty → one external route | 0.0.0.0/0 to the verified gateway in DescribeRouteTables |
| aws_security_group.tier[sg-alb] | egress | Empty → one permission | TCP 18080 to sg-app |
| aws_security_group.tier[sg-app] | ingress | Empty → one permission | TCP 18080 from sg-alb |
| aws_security_group.tier[sg-app] | egress | Empty → one permission | TCP 5432 to sg-db |
| aws_security_group.tier[sg-db] | ingress | Empty → one permission | TCP 5432 from sg-app |

DescribeSecurityGroups and DescribeSecurityGroupRules confirmed the four relationships. Separate child declarations explain why the route and permissions were absent at parent creation. Empty unused route target strings are omitted during comparison. The check verifies the actual target and rejects additional populated targets. Default tags changed representation only. The second refresh-only and ordinary plans each exited 0 in all three sessions. No unexpected modification was accepted or hidden, no ignore rules introduced, no security assertion relaxed and no shared code changed.

### Comparative measurements

Local container data only. Cgroup CPU includes supervision. Sampled tmpfs can miss spikes. A dash means no comparable measurement. The timing windows differ and cannot benchmark AWS. The [bootstrap](M3-EXP02.md#phase-b2-execution--2026-12-16-utc), [B](#phase-b-measurements-and-cleanup), [C](#resource-measurements-and-cleanup), [D](#tf-051-and-tf-052--pass) and [E](#measurements-and-repeatability) records retain individual measurements.

| Workload | Seconds and scope | Peak bytes | CPU seconds | Sampled KiB | Outcome |
| --- | --- | ---: | --- | ---: | --- |
| EXP02 B2 | 0.786 to authenticated readiness | 696119296 | 1.745 | — | Clean shutdown |
| B final identity run | 2.413 init, 4.958 validate, 0.805 providers, 8.363 plan | 1638879232 | 23.163 | 28 | No managed resources |
| C detached 1 | 113.159 summed timed stages | 1590042624 | 146.968 | 44 | Baseline restored |
| C detached 2 | 84.218 summed timed stages | 1587318784 | 111.389 | 44 | Baseline restored |
| D detached ×3 | 87.608–89.063 sessions, mean 88.486 | 1520463872–1576038400 | 114.598–116.848 | 44 | 3 clean |
| E1 VPC | 93.185 session | 1681612800 | 120.468 | 48 | Baseline restored |
| E2 network ×3 | 136.138–138.281 sessions, mean 137.442 | 1570447360–1602908160 | 176.161–178.738 | 168 | 3 clean |

No reported timeout or OOM in qualifying runs. No unexpected drift, replacement or residual experiment resources in accepted lifecycles. Drift and replacement do not apply to bootstrap or identity reads. All listed cleanups succeeded. D's deliberate timeout and earlier inconclusive TLS timeout remain separate in the [negative evidence](#tf-041-through-tf-050--pass). No inference about larger graphs, parallel execution or production capacity.

### Outstanding risks and future verification

None of these is an unmet mandatory EXP03 criterion under the approved scope. No owner risk acceptance is inferred.

| Item | Evidence class and disposition |
| --- | --- |
| Python publisher authentication | NOT_TESTED cryptographic assurance. Open supply-chain limitation. Seek verifiable publisher evidence or an explicit owner decision before relying on that assurance |
| Independent emulator package checksum | NOT_TESTED. Retain the verified signature and byte pin |
| Interrupted apply and recovery | NOT_TESTED. A separately authorized future test would be needed. TF-048/050 tested plans |
| Intermediate gateway detach | NOT_TESTED transition. VERIFIED_EMULATOR for attachment and final absence only |
| SDK retries, waiter sequences and provider TLS protocol | NOT_TESTED directly. No full traces. Python control TLS and provider read evidence remain distinct |
| AWS-equivalent IAM and resource policies | UNSUPPORTED assurances. Tested STS GetCallerIdentity and limited rejected credentials do not demonstrate authorization policy enforcement |
| Regional and account isolation | UNSUPPORTED assurances. Region selection and signing prove configuration only |
| Actual routing, traffic filtering and effective Security Group enforcement | DEFERRED_REAL_AWS. Require separately approved connectivity and denial tests |
| AWS workload runtime, resilience and production behavior | DEFERRED_REAL_AWS. Future staged validation under ADR-010 and ADR-011 |
| Historical governance | M2.8 remains blocked. M3.1-F01 remains a separately governed open finding. M3.2 retains Cost & Private Connectivity Design. Preserve Checkov CKV2_AWS_5 attachment deferrals for M3/M4 and CKV2_AWS_11 flow logs for M7 |

### Architecture and roadmap recommendations

The [architecture overview](../architecture/overview.md#experimental-validation-boundaries) keeps application testing, emulator configuration evidence and the AWS target separate. Preserve ADR-001–011. All six proposals remain **Proposed** pending explicit decisions.

| ADR | Recommendation |
| --- | --- |
| 012 | Retain local-first direction and require EXP04 application regression evidence before adoption review |
| 013 | Advance the pinned emulator candidate to later review. Three clean module runs meet the experimental prerequisite only |
| 014 | Recommend separate roots and ephemeral state on the demonstrated baseline. Recheck parity on module changes |
| 015 | Retain real local Go and PostgreSQL testing. Verify persistence, migration recovery and readiness transitions in EXP04 |
| 016 | Recommend continued operation-level classification and provenance review, retaining failed attempts |
| 017 | Keep explicit scope, identity, cost and teardown authorization for any AWS work |

Recommend **M3-EXP04** subject to separate authorization. EXP05 automation design and EXP06 adoption review remain later gates. No subsequent milestone started.

### Repository review and reproduction

VERIFIED_STATIC and VERIFIED_LOCAL_RUNTIME. The original lab tree aaabee0850e6dcd7be9b9f1755c09f748cf0f499 and module tree e8a18de5fffbfe975321ce97cee5c92afdde067e at c0d9d57 match the working tree. No lab root execution, application changes, shared Terraform changes, workflow changes or ADR promotions. No changes to Git hooks or signing.

For historical reproduction use [B preparation](#phase-b-reproduction), [C](#reproduce-offline), [D](#scope-and-reproduction) and [E](#reproduction-and-isolation) under their stated prerequisites. The B verifier uses public distribution downloads. Rebuilding can produce a different local image ID. Never substitute it for the approved retained B image. For offline replay with that image, start with --terraform-regression. Run E1 before E2 and review each of three independent E2 runs. Commands were cross-checked against the runner. F did not rebuild, download, initialize, plan, apply or replay any lifecycle.

From the repository root, the following checks require only local inputs and the approved local Docker engine.

```bash
set -euo pipefail
docker image inspect --format '{{.Id}} {{.Os}}/{{.Architecture}}' localhost/cloudcitadel-exp03:phase-b-ed0bdfcbcc89 localhost/cloudcitadel-exp02:b2-5e15bdec2015
sha256sum /usr/bin/terraform infra/environments/lab/.terraform.lock.hcl tests/infrastructure/emulator/*/*
sha256sum infra/environments/lab/.terraform/providers/registry.terraform.io/hashicorp/aws/6.74.0/linux_amd64/terraform-provider-aws_v6.74.0_x5
cat infra/modules/network/*.tf | sha256sum
for script in scripts/emulator/*.sh; do bash -n "$script"; done
python3 -B -c 'import ast,pathlib; [ast.parse(p.read_text()) for p in pathlib.Path("scripts/emulator").glob("*.py")]'
bash scripts/emulator/check_overrides.sh
CHECKPOINT_DISABLE=1 terraform fmt -check -recursive tests/infrastructure/emulator
git diff --exit-code c0d9d57 -- infra app docs/adr
git diff --check
git diff --cached --exit-code
git status --short --untracked-files=all
```

Shell and Python parsing, 20 host guards, fixture formatting, local references, TF-001–052 coverage, hashes and whitespace passed. Reviewed tracked changes and untracked text files including ignored experiment directories. No experiment state, binary plans, raw credentials, private keys or unexpected generated files found in the changes or experiment roots. Existing local caches are separate. Ignore rules cover state, backups, plans, keys and .aws directories. Added narrow coverage for copied emulator session files. Ignore rules cannot protect arbitrarily renamed files. Keep runtime material in disposable storage.

### Repository inventory and proposed commits

Paths in braces denote individual files. Groupings are suggestions only. Keep the runner and all files required by its build contexts together.

| Proposed message | Files |
| --- | --- |
| chore(emulator): guard disposable session artifacts | Modified .gitignore |
| test(emulator): verify offline Terraform and isolated network lifecycles | Modified scripts/emulator/{phase_c.py,run.sh}. New scripts/emulator/{Dockerfile.terraform,Dockerfile.gateway,verify_terraform.sh,terraform_image.sh,terraform_init.py,check_overrides.sh,negative.py,gateway.py,vpc.py,network.py} and tests/infrastructure/emulator/{identity/main.tf,identity/offline.tfrc,internet-gateway/main.tf,vpc/main.tf,network/main.tf} |
| docs(emulator): close M3-EXP03 and record adoption limits | Modified README.md and docs/architecture/overview.md. New docs/milestones/M3-EXP03.md |

**M3-EXP03 PHASE F — APPROVED AND CLOSED** · **M3-EXP03 — COMPLETED** · **M3-EXP04 — NOT STARTED**.
