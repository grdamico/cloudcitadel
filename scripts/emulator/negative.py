"""Phase D controlled failures. All inputs live on disconnected session tmpfs."""
import configparser
import os
from pathlib import Path
import shutil
import signal
import subprocess
import time

import terraform_init as tf
from probe import require

MAIN = Path("/main.tf")
CLI = "/opt/terraform/terraform"
PLAN = [CLI, "plan", "-no-color", "-input=false", "-parallelism=1", "-var=revision=v1",
        "-detailed-exitcode"]
PRIOR = Path("/tmp/previous")


def rejection(test, result, allowed):
    output = (result.stdout + result.stderr).lower()
    reasons = [reason for reason in allowed if reason.encode() in output]
    print(test, "exit", result.returncode, "matched", reasons)
    if not reasons:
        # Fixed vocabulary only. Do not retain or print the raw provider output.
        print("diagnostics", [word for word in ("certificate", "checksum", "mirror", "invalid",
              "credentials", "connection", "provider", "timeout", "interrupt", "cancel", "failed",
              "403", "401", "expired", "signature", "token", "tls", "eof") if word.encode() in output])
    require(result.returncode == 1 and reasons, test)


def guard_tests(env, preflight):
    candidate = tf.HOME / "candidate.tf"
    for test, old, new, expected in (
        ("TF-043", "hashicorp/aws", "test/unapproved", "provider"),
        ("TF-044", 'backend "local"', 'backend "remote"', "backend"),
        ("TF-045 missing", 'sts = "https://127.0.0.1:9297"', "", "endpoint"),
        ("TF-045 changed", "127.0.0.1:9297", "127.0.0.1:9999", "endpoint"),
        ("TF-049", "", "", "fresh session"),
    ):
        candidate.write_text(MAIN.read_text().replace(old, new))
        stale = tf.WORK / "terraform.tfstate"
        if test == "TF-049":
            stale.write_text('{"version":4,"lineage":"synthetic"}')
        try:
            preflight(env, candidate)
        except RuntimeError as err:
            require(str(err) == expected, test)
            print(test, "guard rejected", expected, "before init")
        else:
            raise RuntimeError(test)
        finally:
            stale.unlink(missing_ok=True)
            candidate.unlink()
    preflight(env, MAIN)


def dependency_tests(env):
    for test in ("TF-041", "TF-042"):
        root = tf.HOME / test
        root.mkdir()
        shutil.copyfile(MAIN, root / "main.tf")
        shutil.copyfile(tf.FIXTURE / tf.LOCK, root / tf.LOCK)
        mirror = root / "mirror"
        if test == "TF-042":
            fake = mirror / tf.PACKAGE
            fake.mkdir(parents=True)
            (fake / "terraform-provider-aws_v6.74.0_x5").write_bytes(b"synthetic invalid package")
        config = root / "offline.tfrc"
        config.write_text((tf.FIXTURE / "offline.tfrc").read_text().replace(str(tf.MIRROR), str(mirror)))
        result = subprocess.run([CLI, "init", "-lockfile=readonly", "-input=false", "-no-color"],
                                env=dict(env, TF_CLI_CONFIG_FILE=str(config), TF_DATA_DIR=str(root / "data")),
                                cwd=root, capture_output=True, timeout=60)
        rejection(test, result, ["no such file or directory", "cannot search"] if test == "TF-041"
                  else ["doesn't match any of the checksums", "does not match any of the checksums"])
        require((root / tf.LOCK).read_bytes() == (tf.FIXTURE / tf.LOCK).read_bytes(), "changed lock")
        shutil.rmtree(root)


def remember(env):
    PRIOR.mkdir()
    for key in ("AWS_SHARED_CREDENTIALS_FILE", "AWS_CA_BUNDLE"):
        shutil.copyfile(env[key], PRIOR / key)


def reject_plans(env):
    credentials = Path(env["AWS_SHARED_CREDENTIALS_FILE"])
    ca = Path(env["AWS_CA_BUNDLE"])
    require((PRIOR / "AWS_CA_BUNDLE").read_bytes() != ca.read_bytes(), "same CA")
    require((PRIOR / "AWS_SHARED_CREDENTIALS_FILE").read_bytes() != credentials.read_bytes(), "same keys")
    for case in ("ca", "key", "secret", "stale"):
        trial = env.copy()
        bad = tf.HOME / "synthetic"
        if case == "ca":
            trial["AWS_CA_BUNDLE"] = str(PRIOR / "AWS_CA_BUNDLE")
            expected = ["certificate signed by unknown authority"]
        else:
            if case == "stale":
                trial["AWS_SHARED_CREDENTIALS_FILE"] = str(PRIOR / "AWS_SHARED_CREDENTIALS_FILE")
            else:
                cfg = configparser.ConfigParser(interpolation=None)
                cfg.read(credentials)
                field = "aws_access_key_id" if case == "key" else "aws_secret_access_key"
                value = cfg["default"][field]
                cfg["default"][field] = value[:-1] + ("A" if value[-1] != "A" else "B")
                with bad.open("w") as stream:
                    cfg.write(stream)
                trial["AWS_SHARED_CREDENTIALS_FILE"] = str(bad)
            expected = ["signaturedoesnotmatch"] if case == "secret" else ["invalidclienttokenid"]
        print("inject", case)
        result = subprocess.run(PLAN, cwd=tf.WORK, env=trial, capture_output=True, timeout=90)
        bad.unlink(missing_ok=True)
        rejection(("TF-046 " if case == "ca" else "TF-047 ") + case, result, expected)
    shutil.rmtree(PRIOR)


def disruption(env, emulator, mode):
    # Pause the endpoint until the actual provider TCP handshake is in flight.
    emulator.send_signal(signal.SIGSTOP)
    child = subprocess.Popen(PLAN, cwd=tf.WORK, env=env, stdout=subprocess.PIPE,
                             stderr=subprocess.PIPE, start_new_session=True)
    try:
        until = time.monotonic() + 60
        while not any(r.split()[2:4] == ["0100007F:2451", "01"]
                      for r in Path("/proc/net/tcp").read_text().splitlines()[1:]):
            require(time.monotonic() < until and child.poll() is None, "no pending TLS connection")
            time.sleep(.025)
        print("in-flight provider connection", mode)
        if mode == "timeout":
            try:
                child.communicate(timeout=.25)
            except subprocess.TimeoutExpired:
                os.killpg(child.pid, signal.SIGKILL)
                child.communicate(timeout=5)
                require(child.returncode == -9, "deadline termination")
                print("TF-050 deadline expired, child exit", child.returncode)
                return
            raise RuntimeError("deadline missed")
        if mode == "interrupt":
            child.send_signal(signal.SIGINT)
            time.sleep(.3)
        else:
            # A graceful SIGTERM may finish the queued request before stopping.
            emulator.kill()
            require(emulator.wait(timeout=5) == -signal.SIGKILL, "loss injection")
            print("emulator terminated by SIGKILL")
        if emulator.poll() is None:
            emulator.send_signal(signal.SIGCONT)
        out, err = child.communicate(timeout=60)
        result = subprocess.CompletedProcess(PLAN, child.returncode, out, err)
        if mode == "interrupt":
            rejection("TF-050 interrupt", result, ["interrupt", "cancelled", "canceled"])
        else:
            rejection("TF-048 during plan", result, ["connection refused", "connection reset by peer"])
            result = subprocess.run(PLAN, cwd=tf.WORK, env=env, capture_output=True, timeout=60)
            rejection("TF-048 unavailable", result, ["connection refused"])
    finally:
        if emulator.poll() is None:
            emulator.send_signal(signal.SIGCONT)
        if child.poll() is None:
            os.killpg(child.pid, signal.SIGKILL)
            child.wait(timeout=5)


def run(mode, preflight):
    require(mode in ("negative", "timeout", "interrupt"), "mode")
    if mode == "negative":
        tf.main(remember)
        shutil.rmtree(tf.HOME)

    def test(env, proc):
        if mode == "negative":
            guard_tests(env, preflight)
            dependency_tests(env)
        preflight(env, MAIN)
        tf.initialize(env, MAIN)
        # Bound failed SDK retries so transport errors surface within the plan deadline.
        # Only the failure harness has this file. No change to endpoints or validation.
        (tf.WORK / "override.tf").write_text('provider "aws" { max_retries = 1 }\n')
        control = subprocess.run(PLAN, cwd=tf.WORK, env=env, capture_output=True, timeout=90)
        require(control.returncode == 2 and b"1 to add, 0 to change, 0 to destroy" in control.stdout,
                "fault fixture control")
        print("positive plan exit 2, one planned gateway, no apply")
        if mode == "negative":
            reject_plans(env)
            # Retain this session's local inputs only until the unavailable-endpoint test ends.
            for field in ("AWS_CONFIG_FILE", "AWS_SHARED_CREDENTIALS_FILE", "AWS_CA_BUNDLE"):
                copy = tf.HOME / field
                shutil.copyfile(env[field], copy)
                env[field] = str(copy)
        disruption(env, proc, mode)

    tf.main(fault=test, expected_exit=-signal.SIGKILL if mode == "negative" else 0)
