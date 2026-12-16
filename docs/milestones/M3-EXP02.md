# M3-EXP02 — Secure AWS Emulator bootstrap and isolation proof of concept

## Formal closure

**M3-EXP02 — COMPLETED** · Owner approval recorded 2026-12-16

**Phase A — APPROVED** · **Phase B1 — APPROVED AND CLOSED** · **Phase B2 — APPROVED AND CLOSED** · **Phase C — APPROVED AND CLOSED**

The owner accepted the scoped local bootstrap and isolation proof of concept. This closure consolidates prior execution evidence. Only cleanup and repository checks were repeated at closure.

| Acceptance evidence | Result | Classification |
| --- | --- | --- |
| [B1 artifact verification](#phase-b1-evidence-and-blockers) | AWS publishing fingerprint and detached signature matched. Debian metadata and SHA-256 identified the amd64 1.0.1285-1 package. No independent published package checksum was found. | VERIFIED_STATIC for package authentication and identity. Independent checksum comparison NOT_TESTED. |
| [B2 bootstrap](#phase-b2-execution--2026-12-16-utc) | Reauthenticated the package, confirmed the pinned Linux amd64 base and emulator commit, matched the independent curl signing fixture and reached authenticated readiness in 0.786 s within the approved limits. | VERIFIED_LOCAL_RUNTIME for local controls and measurements. VERIFIED_EMULATOR for the signed STS response. |
| [C01–C11](#phase-c-evidence--2026-12-16-utc) | All 11 scoped checks passed across four disposable sessions. The table below distinguishes policy fixtures, observed runtime controls, authentication responses and recovery. | VERIFIED_LOCAL_RUNTIME for C01–C05, C09 and C10. VERIFIED_EMULATOR for C06–C08 and C11. |

**Remaining limits.** Cryptographic publisher authenticity of the Python base image remains unresolved despite the pinned digest and available provenance metadata. STS evidence covers only the tested SigV4 GetCallerIdentity request to AWS Emulator v1.0.1285 on loopback. A valid session returned 200. An altered key, incorrect secret and unsigned request each returned 403. AWS-equivalent IAM, resource-policy enforcement and regional or account isolation have not been established. These assurances are UNSUPPORTED by this experiment. Effective AWS controls remain DEFERRED_REAL_AWS. Terraform integration remains NOT_TESTED.

**Cleanup confirmed** at 12:30:57 UTC on 2026-12-16. Read-only inspection of the default Docker context found zero matching running or stopped experiment containers, including zero descendants of the retained B2 image. No B1, B2 or Phase C staging directories matching the runner prefixes remained in /tmp. Session credentials and certificates used disposable storage. The pinned base, reusable B2 image and existing build cache are intentionally retained. This check does not establish forensic erasure.

**Governance.** AWS Emulator remains a candidate under [EXP01](M3-EXP01.md#owner-decisions). M3-EXP03 has not started. Any subsequent experiment requires explicit human authorization. Real AWS deployment remains unauthorized. ADR-012 through ADR-017 remain Proposed. M2.8 remains blocked, M3.1-F01 remains open and M3.2 retains Cost & Private Connectivity Design.

## Phase C evidence — 2026-12-16 UTC

The [runner](../../scripts/emulator/run.sh) and [Phase C checks](../../scripts/emulator/phase_c.py) completed with exit 0. No unexpected boundary violation was observed. Four independent containers reused the exact B2 image, with the test code streamed through stdin to isolated Python instead of a host mount. The embedded B2 probe supplied signing and positive identity checks. No build, download, external network test, AWS service call or Terraform operation was performed.

### Reproduce from repository root

Use the default local Docker engine with the retained B2 image and an AWS-free shell. The phase flag is required for offline execution. The no-argument runner remains the B2 preparation path. If the image is absent, stop. The offline path sets --pull=never.

```bash
set -euo pipefail
image=sha256:5e15bdec2015fb13495b9385ff029dddee4e6fefe9bc1d6973803c79699d0e82
docker image inspect "$image" --format '{{.Id}} {{.Os}} {{.Architecture}}'
bash -n scripts/emulator/run.sh
for key in AWS_PROFILE AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_WEB_IDENTITY_TOKEN_FILE AWS_CONTAINER_CREDENTIALS_FULL_URI AWS_CONFIG_FILE AWS_SHARED_CREDENTIALS_FILE AWS_ENDPOINT_URL; do
    if out=$(env -i PATH="$PATH" "$key=synthetic" bash scripts/emulator/run.sh --offline-checks 2>&1); then exit 1; fi
    [[ "$out" == "Remove inherited AWS settings before bootstrap" ]]
done
scripts/emulator/run.sh --phase-c
docker ps -aq --filter "ancestor=$image" | wc -l
find /tmp -maxdepth 1 -name 'cloudcitadel-session.*' -type d | wc -l
```

### Observed outcomes

| ID | Expected | Actual | Evidence |
| --- | --- | --- | --- |
| C01 | Loopback only and no off-loopback route | Only lo, zero IPv4 route rows and three IPv6 rows all on lo. Checked before launch, while running and after normal termination. | VERIFIED_LOCAL_RUNTIME |
| C02 | Restricted processes and container | Supervisor and emulator UID/GID 65532, all five checked capability sets zero, NoNewPrivs 1, seccomp mode 2, read-only root, restricted tmpfs, no socket. Cgroups showed 2 CPU quota, 2 GiB memory, zero swap and 128 PIDs. Docker inspection confirmed network none, unprivileged mode, no ports or host binds. | VERIFIED_LOCAL_RUNTIME |
| C03 | Reject inherited credentials and profiles before use | All nine host injections above failed at the runner guard before Docker. The offline harness separately rejected nine synthetic settings including HTTPS proxy and credential source overrides. | VERIFIED_LOCAL_RUNTIME |
| C04 | Reject missing or changed endpoints and redirects | Harness rejected absent, empty, alternate host, HTTP, alternate port and extra path settings. B2 target matched the literal HTTPS loopback address. Mocked 302 produced one request and an error. | VERIFIED_LOCAL_RUNTIME |
| C05 | Reject incorrect certificate trust | Empty client trust store rejected the live certificate with verification code 18. Session CA and IP validation succeeded with TLS 1.3. | VERIFIED_LOCAL_RUNTIME |
| C06 | Reject altered synthetic session access key | HTTP 403 InvalidClientTokenId | VERIFIED_EMULATOR |
| C07 | Reject incorrect signing secret | HTTP 403 SignatureDoesNotMatch | VERIFIED_EMULATOR |
| C08 | Reject unsigned request | HTTP 403 MissingAuthenticationToken | VERIFIED_EMULATOR |
| C09 | Fail locally after emulator loss | After TERM and exit 0, repeated the B2 connection path with session inputs held in memory. Loopback refused the connection in 1.182 ms. No fallback observed. Both generated files were absent. | VERIFIED_LOCAL_RUNTIME |
| C10 | Clean up after timeout and interruption | Two fresh sessions reached authenticated readiness. The 40-second client deadline returned 124 in one. Targeted container SIGKILL returned container exit 137 with OOMKilled false in the other. Both cleanup traps succeeded. | VERIFIED_LOCAL_RUNTIME |
| C11 | Fresh isolated session succeeds | Fourth container created a new home and session files. Verified TLS 1.3 and signed STS HTTP 200, then clean shutdown and removal. | VERIFIED_EMULATOR |

The main session returned valid STS identities over TLS 1.3 before and after the authentication negatives. Only sanitized statuses and error codes were recorded. No production identities were involved. Each cleanup trap checked container ID absence and removal of its private working directory. Independent follow-up at 12:27 UTC counted **zero** remaining containers from the image and **zero** matching staging directories. Forced teardown removes tmpfs with its container. No claim of forensic erasure or cleanup after a host crash.

### Limits and review gate

C03 and C04 include runner and harness policy checks. B2 uses a fixed endpoint. The redirect fixture was mocked. C09 reused in-memory trust and credentials to isolate connection failure from file removal. C11 demonstrated fresh storage without comparing secret bytes. Network evidence covers the observed namespace under a trusted host and daemon. No public destination was probed.

**UNSUPPORTED** for this security assessment are AWS-equivalent IAM and resource-policy enforcement, regional/account isolation and real AWS network enforcement. The three authentication rejections apply only to the tested STS request and emulator build. See [AWS security limitations](https://docs.aws.amazon.com/emulator/latest/userguide/security.html). No emulator authentication case required an unsupported exception. **Base-image cryptographic publisher authenticity remains unverified.** Digest matching and available provenance metadata do not resolve it.

The owner accepted these results at formal closure. Earlier phase records below preserve the original blockers and design assumptions as historical evidence.

## Phase B2 execution — 2026-12-16 UTC

**B01 resolved.** After Docker Desktop startup, the sandbox denied socket access. The authorized host check reached the default WSL context, Engine and CLI 29.7.2, Compose v5.5.1, Linux x86_64, 16 CPUs, 7166164992 bytes engine memory, cgroup v2, seccomp and the none network (null driver). Memory, swap, CPU quota and PID limits were available. WSL had about 2.2 GiB available memory, 938 GiB free staging space and 140 GiB free on C. The build completed within available storage.

### Reproduction and integrity

From the repository root run [scripts/emulator/run.sh](../../scripts/emulator/run.sh) on this approved local Docker setup with no AWS variables. Preparation needs public distribution access. The Desktop credential helper timed out on the initial pull. A private temporary Docker CLI configuration allowed anonymous access without modifying host settings. The runner uses that configuration for the default local engine. The B1 platform digest was pulled and inspected as linux/amd64. Buildx exposed Linux amd64 SLSA provenance metadata on the recorded official index. No independent cryptographic image publisher verification was established. The probe checked Python 3.13.18 and Bookworm.

On both attempts the detached signature, pinned fingerprint, package SHA-256 and Debian name, version and architecture matched B1. No independent publisher checksum comparison was available. Only package data was extracted, preserving THIRD_PARTY_LICENSES. The [Dockerfile](../../scripts/emulator/Dockerfile) uses only the pinned base and local copies. Build networking was none with pull disabled. Builder metadata resolution can still occur during preparation. Only the running container is the disconnected workload.

### Results

| Check | Evidence |
| --- | --- |
| Independent fixture | curl 8.5.0 signed a synthetic POST to a temporary loopback HTTP listener with --aws-sigv4 aws:amz:eu-central-1:sts, synthetic user fixture and secret synthetic, Host 127.0.0.1:9297, X-Amz-Date 20261216T000000Z, form content type and the exact BODY in [probe.py](../../scripts/emulator/probe.py). The resulting signature matched the standard-library implementation locally and inside the image. No external credential or SDK was used. This covers the fixed request only. |
| First attempt | Container controls passed. Python exited 2 before emulator launch because the private staging mode prevented UID 65532 from reading the probe. Fixed the probe copy to mode 0444. Removed the failed image by ID without pruning. |
| Configuration | Docker inspection verified none networking, UID/GID 65532, read-only root, all capabilities dropped, no-new-privileges, no privilege, published ports, bind mounts or socket. Only /tmp was declared as writable tmpfs (64 MiB). HOME was newly created there. Telemetry disabled by flag and environment, metadata disabled, signature authentication left enabled. |
| Limits | Inspection verified 2 CPUs, 2147483648 bytes memory and equal memory-plus-swap ceiling, 128 processes. No OOM kill. |
| Build identity | Emulator 1.0.1285, commit 2a20f83e32fec589daf360f3642fca417d01704f. The check matched version and commit. Release date was not independently asserted. |
| VERIFIED_EMULATOR | Fresh session CA and IP hostname verification negotiated TLS 1.3 to https://127.0.0.1:9297. Session-signed STS GetCallerIdentity returned HTTP 200 with consistent account, ARN and user ID fields. No identity data logged. |
| Measurements | 0.786 seconds from emulator launch through authenticated readiness, including TLS and response validation. Container cgroup peak 696119296 bytes and 1745363 microseconds aggregate CPU time through shutdown, including supervisor and version check. Docker image Size 467825243 bytes, distinct from unpacked storage. |
| Cleanup | SIGTERM returned zero. Overall exit zero. Both session containers and private staging trees removed. Final container absence and both directories checked. Tmpfs credentials and CA discarded with container removal. No global pruning. |

Retain only the pinned Python base, successful reusable experiment image sha256:5e15bdec2015fb13495b9385ff029dddee4e6fefe9bc1d6973803c79699d0e82 and Docker build cache for subsequent authorized work. The runner leaves built images local. Check ownership before removing obsolete experiment images. No Terraform, hosted services or real AWS APIs were used. Historical design and earlier blocked observations follow below.

### Historical B2 proposal for Phase C

Use the existing test contract below in disposable sessions. First inspect namespace routes, effective privileges, mounts and limits. Next reject synthetic inherited settings, missing endpoints and redirects using local fixtures. Test wrong CA, altered key, wrong secret and unsigned requests separately with a positive control. Terminate the emulator and prove bounded local failure. Exercise timeout and interrupted cleanup, verify absence of containers and files, then repeat with fresh credentials. Require sanitized per-case results and no external probes. Stop on any unexpected outcome. B2 provides no negative-test evidence, effective AWS enforcement or Terraform acceptance.

## Earlier blocked Phase B2 preflight — 2026-12-16 10:25 UTC

The owner accepted and closed B1 and conditionally authorized isolated bootstrap implementation after successful preflight. **B01 remains open.** No additional B2 approval is pending within this scope. Phase C requires separate authorization.

| Check | Observation |
| --- | --- |
| WSL2 | Linux x86_64. The Docker Desktop launcher reported “The command 'docker' could not be found in this WSL 2 distro.” inside and outside the sandbox. /var/run/docker.sock was absent. |
| Windows CLI | docker.exe context show returned desktop-linux and docker.exe compose version returned v5.5.1. Compose availability in WSL remains unverified. |
| Engine and none network | Both docker.exe info and docker.exe network inspect none failed to connect. Windows reported “The system cannot find the file specified.” for //./pipe/dockerDesktopLinuxEngine. The cause was not established. |
| Capacity | WSL reported 4.6 GiB available memory and 938 GiB free on the shared project and /tmp filesystem. Engine platform, storage, memory, CPU and PID limit support and the none driver remain unverified. |

Resume after Docker Desktop's Linux engine is reachable and WSL integration works. Repeat all preflight checks before artifact preparation. No settings changed. No downloads, image builds, runtime files, containers or credentials were created by B2. Cleanup was unnecessary. Package revalidation, base image retrieval, signer implementation and independent fixtures, effective configuration, startup, version, TLS, identity, resource measurements and shutdown are NOT_TESTED. B1 evidence below remains historical. No AWS service calls or Terraform operations occurred.

## Phase B1 evidence and blockers

**B01 open, blocks B2.** On 2026-12-16 the WSL2 shell resolved the Windows Docker Desktop launcher under /mnt/c/Program Files/Docker/Docker/resources/bin/docker. Inside and outside the sandbox, docker context show, compose version, version, info and network inspect none returned “The command 'docker' could not be found in this WSL 2 distro.” The default /var/run/docker.sock was absent. Active context, Compose version, Linux daemon connectivity and isolation capabilities remain unknown. Check Docker Desktop is running in Linux container mode and check [WSL integration](https://docs.docker.com/desktop/features/wsl/) for this distribution. Recheck from a fresh WSL shell. No reinstallation indicated or settings changed.

**B02 resolved for artifact authentication (VERIFIED_STATIC).** On 2026-12-16 at 09:46 UTC, retrieved the [Debian package](https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/aws-emulator_1.0.1285-1_amd64.deb), [detached signature](https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/aws-emulator_1.0.1285-1_amd64.deb.sig) and [publishing key](https://downloads.aws.com/keys/gpg/current.asc) over verified HTTPS. A private temporary GnuPG home contained only the single primary key matched before import against the independently retrieved [AWS fingerprint](https://docs.aws.amazon.com/emulator/latest/userguide/getting-started-linux.html). GnuPG 2.4.4 returned exit 0, GOODSIG and VALIDSIG with RSA fingerprint 98BCF336A3BE53B734E967C52E5BF49BD940F624 for SSM Publishing. TRUST_UNDEFINED reflects the isolated trust database. Identity assurance uses the documented fingerprint. No invalid, expired or revoked status appeared.

| File | Locally calculated SHA-256 |
| --- | --- |
| aws-emulator_1.0.1285-1_amd64.deb | `af75aea3be35ff8ea297215638c5abbbf6dfd3f1a387a33934ddfa9457f00db3` |
| Detached signature | `d38cbb0566c022f1a93f6e2f19f97626b2302491893aa7b7fa7d8e5dcf0b63a0` |
| Public key file | `33f40fa3b822167ba2139368242a220bf9c8d753044947fa83bb1db1fd04b9ad` |

Independent checksum comparison **NOT_TESTED**. No authoritative package checksum was found in the reviewed publisher documentation, release metadata or response headers. The hash pins the authenticated bytes for reproduction.

After authentication, dpkg-deb reported aws-emulator 1.0.1285-1 amd64, maintained by Amazon Web Services, requiring libc6 >= 2.17. The upstream version matches v1.0.1285 with Debian revision 1. Runtime commit verification remains pending. The 295664632-byte archive listed four directory entries and two regular files under /opt/aws-emulator, THIRD_PARTY_LICENSES (1694077 bytes) and bin/aws-emulator (1386769936 bytes). Control archive entries included control, postinst and postrm. Only listings and metadata were inspected. No scripts or binaries ran. Temporary directory removal was confirmed. B2 must reacquire, reauthenticate and match the pinned digest before extraction. Invoke the absolute binary path since package installation is excluded.

**Base image (DOCUMENTED_ONLY).** Docker Hub library/python tag metadata rechecked on 2026-12-16 mapped the multi-platform index sha256:f0fa218d5b06f9b9235024fa061cde2cb141f726de52134471053d2d9b5324a3 to the Linux amd64 manifest below. The [Docker Official Images catalog](https://github.com/docker-library/official-images/blob/master/library/python) listed 3.13.18-slim-bookworm and 3.13-slim-bookworm together, with [build source](https://github.com/docker-library/python/tree/152874b138f0b1c4699fbdcb52b174608cfbfff5/3.13/slim-bookworm). No layer pull, signature, build attestation or runtime verification was performed. Use the platform digest below, never the moving tag.

**B2 gate at B1 closeout.** Require owner authorization and restored Docker access before implementation, image preparation or isolated bootstrap. Preserve all Phase A controls. Confirm free space for multiple copies of the 1.39 GB executable, base compatibility and enforced resource limits. Phase C remains separate.

## Host observation

Ubuntu 24.04.1 x86_64 under WSL2 kernel 6.6.87.2-microsoft-standard-WSL2. nproc reported 16, free reported 6.7 GiB total and 4.5 GiB available with 2 GiB swap. Project and /tmp shared 938 GiB free. Docker daemon capacity is unknown. Root cgroup cpu.max and memory.max were absent. The process has a network namespace, zero effective capabilities and seccomp filtering. These observations do not demonstrate isolation.

Docker CLI, Compose and engine queries reported unavailable WSL integration. The default socket was absent and a separate outside-sandbox engine query also failed. Historical Docker access does not establish current availability. An owner-provided working Docker environment is required. No settings changed. AWS CLI was absent from PATH. Terraform 1.17.2 and the lab .terraform provider binary for hashicorp/aws 6.74.0 linux_amd64 exist and are excluded from this experiment.

## Dependency and verification manifest

| Input | Pin and evidence | Gate |
| --- | --- | --- |
| AWS Emulator Linux amd64 | [v1.0.1285](https://github.com/aws/aws-emulator/releases/tag/v1.0.1285), expected build commit 2a20f83e32fec589daf360f3642fca417d01704f | Compare isolated version output including date and commit before startup. |
| AWS LTS Debian package | [Publisher index](https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/versions.json) lists 1.0.1285.1. HEAD for aws-emulator_1.0.1285-1_amd64.deb returned 200, 295664632 bytes and adjacent .sig returned 200, 638 bytes. Literal 1.0.1285.1-1 filename returned 403. | Signature and metadata verified in B1. Recheck the recorded package digest and signature on reacquisition. |
| AWS SSM Publishing | [AWS verification instructions](https://docs.aws.amazon.com/emulator/latest/userguide/getting-started-linux.html), primary fingerprint 98BCF336A3BE53B734E967C52E5BF49BD940F624 | Verify detached signature with only the pinned primary key and its valid signing subkeys. |
| Docker Official Image | [python:3.13-slim-bookworm](https://hub.docker.com/v2/repositories/library/python/tags/3.13-slim-bookworm) Linux amd64 manifest sha256:1284ed9f6807edb3fb05db99bce501971395b964ea445bc6d19d4eb5712ffeb6, 44198863 compressed bytes from registry metadata | Pull by digest only. Verify platform and record image ID and Python patch version. No pip dependencies. |
| Host tools | curl 8.5.0, GnuPG 2.4.4, dpkg-deb, sha256sum, Bash, timeout and Docker Engine | Confirm versions, Linux containers, none network, tmpfs, seccomp and resource enforcement before build. Engine version unknown. |

[Versioning](https://docs.aws.amazon.com/emulator/latest/userguide/versioning.html) documents versioned filenames. A versioned URL alone does not authenticate bytes. Never substitute latest.

## Historical Phase A command outline

The following command outline is for future approved reproduction. B1 independently verified the package in temporary storage. Use a private disposable directory, umask 077 and ephemeral GNUPGHOME. Fetch only public distribution files over verified HTTPS. No redirects, package installation or execution.

```bash
docker version
docker info --format '{{.OSType}} {{.Architecture}} {{.SecurityOptions}} {{.NCPU}} {{.MemTotal}}'
docker network inspect none
base=https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS
pkg=aws-emulator_1.0.1285-1_amd64.deb
curl --proto '=https' --max-time 300 -fsSLo "$pkg" --max-redirs 0 "$base/$pkg"
curl --proto '=https' --max-time 60 -fsSo "$pkg.sig" "$base/$pkg.sig"
curl --proto '=https' --max-time 60 -fsSo publisher.asc https://downloads.aws.com/keys/gpg/current.asc
gpg --batch --show-keys --with-colons --fingerprint publisher.asc
gpg --batch --import publisher.asc
gpg --batch --status-fd 1 --verify "$pkg.sig" "$pkg"
sha256sum "$pkg" "$pkg.sig"
dpkg-deb -f "$pkg" Package Version Architecture Depends
dpkg-deb -c "$pkg"
```

Require successful exit codes, exact fingerprint before import, VALIDSIG bound to that primary fingerprint and no revoked, expired or invalid signatures. Reject extra primary keys, unsafe archive paths, unexpected dependencies and identity discrepancies. Record package hash and verify it again immediately before extraction. Stop for owner review before build. No apt, sudo, host installation or global trust changes.

After a distinct build and run approval, propose only scripts/emulator/{Dockerfile,run.sh,probe.py} and the verified manifest update here. Extract reviewed package data with dpkg-deb -x into a fresh staging directory, preserving notices and the expected /opt/aws-emulator layout. Do not execute package maintainer scripts. Build from a minimal context containing only the reviewed runtime tree, Dockerfile and probe. Pin FROM to the same digest. Missing libraries or unexpected layouts stop the experiment.

```bash
base_image=python@sha256:1284ed9f6807edb3fb05db99bce501971395b964ea445bc6d19d4eb5712ffeb6
docker pull --platform linux/amd64 "$base_image"
docker image inspect --format '{{.Id}} {{.Os}} {{.Architecture}}' "$base_image"
dpkg-deb -x "$pkg" "$stage"
docker build --network=none --pull=false --platform linux/amd64 --iidfile "$iidfile" "$context"
docker create --name "$session" --network none --read-only --user 65532:65532 \
  --cap-drop ALL --security-opt no-new-privileges=true --pids-limit 128 \
  --cpus 2 --memory 2g --memory-swap 2g --restart=no --log-driver none \
  --tmpfs /tmp:rw,noexec,nosuid,nodev,size=64m,mode=1777 \
  --env HOME=/tmp/session --env AWS_EC2_METADATA_DISABLED=true \
  --env EMULATOR_TELEMETRY=off "$(cat "$iidfile")"
docker inspect --format '{{.HostConfig.NetworkMode}} {{.HostConfig.Privileged}} {{.Mounts}} {{.HostConfig.PortBindings}}' "$session"
timeout --kill-after=5s 120s docker start -a "$session"
docker inspect --format '{{.State.ExitCode}} {{.State.OOMKilled}}' "$session"
docker rm -f "$session"
```

The future wrapper must enforce the controls below, including inspection before start, unique session identity, error traps and explicit exit checks. Commands alone are insufficient. Prefer an existing owner-approved Linux Docker engine. Docker daemon access is powerful and may require sandbox elevation. Do not enable WSL integration, change group membership or install software without separate approval.

## Historical B2 identity probe design review

Limit the standard-library signer to one [SigV4](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv-create-signed-request.html) STS request. Read only the new emulator_credentials file with interpolation disabled and no profile fallback. Keep keys in memory and include a session token in signed headers only if supplied. Connect directly to 127.0.0.1:9297 with certificate verification required and IP subject alternative name matching enabled. Use a fresh SSLContext for TLS clients loaded exclusively with the session ca.pem. Reject redirects or name mismatches.

Canonicalize POST, path /, empty query, sorted lowercase normalized headers (content-type, host including port, x-amz-date and any token), blank separator, semicolon-joined signed names and lowercase SHA-256 of the exact form bytes Action=GetCallerIdentity&Version=2011-06-15. Join fields with LF. Sign the algorithm AWS4-HMAC-SHA256, UTC timestamp, YYYYMMDD/eu-central-1/sts/aws4_request scope and hashed canonical request on separate lines. Derive HMAC-SHA256 keys successively from AWS4 plus the secret, UTC date, region, sts and aws4_request. Use the final key for the hex signature in Authorization. Send exactly the hashed bytes and signed headers.

Before interpreting emulator responses, compare synthetic fixed-time inputs, canonical hash, scope and signature with independently generated fixtures from a reviewed pinned SDK signer. Fixture generation and SDK dependency approval remain pending. A mismatch blocks the client. Classify TLS, transport, clock and XML parsing errors separately. An unexpected response with a validated signer remains inconclusive until reproduced with an independent client in isolation. If maintaining the signer proves disproportionate, seek approval for a pinned, hash-verified offline botocore signer with explicit credentials and the same endpoint controls. No probe or fixtures implemented in B1.

## Execution boundary and test contract

Use one disposable [network-none container](https://docs.docker.com/engine/network/drivers/none/) with one Python standard-library supervisor and emulator child. No host mounts, Docker socket, host namespaces, devices, published ports, external DNS queries or proxy support. Reject privileged mode and unexpected image environment, mounts or ports before start. Assume a trusted host and daemon. Administrative reattachment or host compromise is outside this proof.

Create a new mode 0700 HOME on tmpfs. Reject inherited AWS profile, credential, web identity, container credential, endpoint override and proxy variables by name without printing values. Construct a minimal child environment. Disable [telemetry](https://docs.aws.amazon.com/emulator/latest/userguide/telemetry.html) with --telemetry off before startup. Keep default SigV4 authentication. Check aws-emulator -v in isolation. Use only https://127.0.0.1:9297 and eu-central-1. Read only current-session [generated files](https://docs.aws.amazon.com/emulator/latest/userguide/point-sdk-to-emulator.html) from HOME/.aws/emulator/9297, rejecting symlinks, wrong owners or insecure credential permissions.

Use direct HTTPS with a fresh TLS client context trusting only ca.pem, hostname checks enabled, no redirects and no SDK fallback chain. Sign the STS Query API POST with the generated key pair using standard-library HMAC and SHA-256. Validate the XML action response, account and ARN structure. Review signing against a fixed synthetic test vector first. A failed probe may indicate a client defect. Never log response bodies, signatures, keys or environment dumps. Limit startup to 30 seconds, each request to 3 seconds and total execution to 120 seconds. Retry only bounded startup connection failures.

| Threat | Control and Phase C test | Expected evidence |
| --- | --- | --- |
| External routing | Check Docker mode, /sys/class/net and IPv4/IPv6 routes before child launch and at shutdown | Only lo, no off-loopback routes. Use synthetic invalid route fixtures without external requests. |
| Host access | Inspect container configuration and effective UID, capabilities, NoNewPrivs and mounts | No privilege, socket, host path or published port. |
| Credential discovery | Inject synthetic profile, key, proxy, metadata and container URI settings independently | Reject before launch, no values logged. |
| Endpoint fallback | Supply missing, alternate host, scheme, port and redirect fixtures | Reject before any alternate connection. |
| TLS substitution | Compare session CA with empty trust context | Verified HTTPS succeeds and wrong trust fails at certificate verification. |
| Unauthenticated access | Compare valid signed identity with altered key, wrong secret and unsigned request | Structured success only for valid credentials. Require authentication errors for negatives. |
| Process loss | Terminate emulator, repeat bounded identity probe | Local failure with no alternate destination. |
| Residue or hang | Exercise normal, startup failure and forced timeout exits | No remaining container, credentials or runtime files. |

At B2 closeout these adversarial cases were NOT_TESTED. The Phase C table above records subsequent results. Record only revision, digests, timestamps, bounded outcomes and cleanup status. These tests cannot prove AWS IAM enforcement. Stop on any unexpected result. No Terraform lifecycle until a separate EXP03 approval.

## Resources, cleanup and rollback

Allow roughly 340 MB compressed downloads plus overhead and provisionally 5 GiB free staging/build space. Total staging size, cache usage, library compatibility and CPU/memory peaks are unverified. Runtime limits above are ceilings. Require zero paid services and zero hosted CI. Local bandwidth, storage, electricity and Docker entitlement remain owner considerations.

On every exit send TERM, allow five seconds, then force-remove only the captured session container ID. Check absence independently. Discard tmpfs, private staging, GPG home and temporary context. Remove only experiment-created image IDs after checking ownership and other references. Avoid global prune. Report retained build cache or cleanup failures. After interrupted host execution reconcile session IDs before retry. Keep only sanitized evidence and the approved digest. Roll back future repository changes through review. No existing application, infrastructure or Git configuration changes are required.
