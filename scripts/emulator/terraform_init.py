"""Offline, data-only EXP03 Phase B. Never emit raw provider diagnostics."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import time

sys.path.insert(0, "/")
import phase_c
import probe
from probe import require

HOME = Path("/tmp/session")
WORK = HOME / "work"
DATA = HOME / "data"
FIXTURE = Path("/opt/fixture")
MIRROR = Path("/opt/provider-mirror")
PACKAGE = Path("registry.terraform.io/hashicorp/aws/6.74.0/linux_amd64")
LOCK = ".terraform.lock.hcl"


def terraform(env, *args):
    start = time.monotonic()
    result = subprocess.run(["/opt/terraform/terraform", *args], env=env, cwd=WORK,
                            capture_output=True, timeout=90 if args[0] == "plan" else 60)
    print(args[0], "exit", result.returncode, "seconds", round(time.monotonic()-start, 3),
          "tmp used KiB", shutil.disk_usage("/tmp").used // 1024)
    if result.returncode:
        # Only report recognized error categories. Never print identities or tokens.
        messages = (result.stdout + result.stderr).lower()
        for hint in ("permission denied", "invalid provider", "failed to install provider",
                     "checksum", "plugin", "no space left", "read-only file system",
                     "unsupported argument", "invalid region", "invalidclienttokenid",
                     "signaturedoesnotmatch", "credentials", "certificate", "x509",
                     "connection refused", "timeout", "no such host", "network is unreachable"):
            if hint.encode() in messages:
                print("diagnostic category", hint)
        raise RuntimeError("Terraform " + args[0])
    return result.stdout


def fresh():
    require(not any(WORK.iterdir()) and not DATA.exists(), "fresh session")


def initialize(env, fixture=FIXTURE / "main.tf"):
    source = FIXTURE / LOCK
    fresh()
    shutil.copyfile(source, WORK / LOCK)
    shutil.copyfile(fixture, WORK / "main.tf")
    print("TF-005 fresh local workspace")
    require(json.loads(terraform(env, "version", "-json"))["terraform_version"] == "1.17.2", "CLI")
    terraform(env, "init", "-input=false", "-lockfile=readonly", "-no-color")
    installed = DATA / "providers" / PACKAGE
    require(installed.is_symlink() and installed.resolve(strict=True) == MIRROR / PACKAGE,
            "provider link")
    require(os.statvfs(installed).f_flag & os.ST_RDONLY and
            os.statvfs(DATA).f_flag & os.ST_NOEXEC, "mounts")
    require((WORK / LOCK).read_bytes() == source.read_bytes(), "lock changed")
    print("TF-008..010 offline init, identical lock and immutable mirror link")
    require(json.loads(terraform(env, "validate", "-json"))["valid"], "validate")
    providers = terraform(env, "providers")
    require(b"registry.terraform.io/hashicorp/aws" in providers, "provider selection")
    require(json.loads(terraform(env, "version", "-json"))["provider_selections"]
            == {"registry.terraform.io/hashicorp/aws": "6.74.0"}, "provider version")
    print("TF-011..012 schema and provider version verified")


def checks(env):
    source = FIXTURE / LOCK
    initialize(env)
    plan = terraform(env, "plan", "-input=false", "-parallelism=1", "-detailed-exitcode", "-no-color")
    # Keep the returned identity in memory only. Do not emit CLI output.
    require(b"data.aws_caller_identity.session: Read complete after" in plan, "no STS read evidence")
    require(not any(WORK.glob("*.tfstate*")) and (WORK / LOCK).read_bytes() == source.read_bytes(),
            "unexpected persistent state or lock change")
    print("TF-013 data-only STS read complete, no changes")


def main(checks=checks, *, fault=None, expected_exit=0):
    os.umask(0o077)
    phase_c.boundary("self")
    probe.check_fixture()
    HOME.mkdir(mode=0o700)
    WORK.mkdir()
    folder = HOME / ".aws/emulator/9297"
    creds, ca, config = folder / "emulator_credentials", folder / "ca.pem", folder / "config"
    env = {"HOME": str(HOME), "AWS_ENDPOINT_URL": phase_c.ENDPOINT, "AWS_REGION": "eu-central-1",
           "AWS_DEFAULT_REGION": "eu-central-1", "AWS_EC2_METADATA_DISABLED": "true",
           "EMULATOR_TELEMETRY": "off"}
    version = subprocess.run([probe.BIN, "-v"], env=env, capture_output=True, timeout=10, check=True)
    info = version.stdout + version.stderr
    require(probe.COMMIT.encode() in info and b"1.0.1285" in info, "emulator identity")
    proc = subprocess.Popen([probe.BIN, "--telemetry", "off"], env=env,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        deadline = time.monotonic()+30
        while not all(p.is_file() for p in (creds, ca, config)):
            require(proc.poll() is None and time.monotonic() < deadline, "startup")
            time.sleep(.05)
        for path in (creds, ca, config):
            require(path.resolve() == path and path.stat().st_uid == 65532, "session path")
        require(not creds.stat().st_mode & 0o077, "credential permissions")
        phase_c.boundary(proc.pid)
        probe.identity(creds, ca)
        print("TF-006..007 isolated STS positive control")
        settings = dict(env, AWS_SHARED_CREDENTIALS_FILE=str(creds), AWS_CA_BUNDLE=str(ca),
                    AWS_CONFIG_FILE=str(config), AWS_DISABLE_HOST_PREFIX_INJECTION="true",
                    TF_DATA_DIR=str(DATA), TF_CLI_CONFIG_FILE=str(FIXTURE / "offline.tfrc"),
                    TF_IN_AUTOMATION="1", TF_INPUT="0", CHECKPOINT_DISABLE="1")
        if fault is None:
            checks(settings)
            phase_c.boundary(proc.pid)
        else:
            fault(settings, proc)
            phase_c.boundary("self")
        print("TF-014 fixed loopback endpoints and network confinement")
    finally:
        if proc.poll() is None:
            proc.terminate()
            require(proc.wait(timeout=5) == 0, "shutdown")
        else:
            require(fault is not None and proc.returncode == expected_exit, "unexpected emulator exit")
        cg = Path("/sys/fs/cgroup")
        print("peak bytes", (cg / "memory.peak").read_text().strip(),
              (cg / "cpu.stat").read_text().splitlines()[0])


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        print("STOP", type(error).__name__, str(error) if type(error) is RuntimeError else "")
        sys.exit(1)
