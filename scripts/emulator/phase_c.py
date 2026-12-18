"""Offline Phase C checks, streamed over stdin to the retained B2 image."""
import configparser
import datetime
import http.client
import os
from pathlib import Path
import socket
import ssl
import subprocess
import sys
import time
import xml.etree.ElementTree as ET
from unittest.mock import patch
from contextlib import redirect_stdout
import io

sys.path.insert(0, "/")
import probe
from probe import require

ENDPOINT = "https://127.0.0.1:9297"


def boundary(pid):
    require([name for _, name in socket.if_nameindex()] == ["lo"], "C01 interface")
    routes = Path("/proc/net/route").read_text().splitlines()[1:]
    require(all(line.split()[0] == "lo" for line in routes), "C01 IPv4")
    v6 = Path("/proc/net/ipv6_route")
    routes6 = v6.read_text().splitlines() if v6.exists() else []
    require(all(line.split()[-1] == "lo" for line in routes6), "C01 IPv6")
    status = dict(line.split(":", 1) for line in Path(f"/proc/{pid}/status").read_text().splitlines())
    for key in ("Uid", "Gid"):
        require(set(status[key].split()) == {"65532"}, "C02 identity")
    for key in ("CapEff", "CapPrm", "CapBnd", "CapInh", "CapAmb"):
        require(int(status[key], 16) == 0, "C02 capabilities")
    require(int(status["NoNewPrivs"]) == 1 and int(status["Seccomp"]) == 2, "C02 process")
    require(os.statvfs("/").f_flag & os.ST_RDONLY, "C02 root")
    require(not Path("/var/run/docker.sock").exists(), "C02 socket")
    mounts = [line.split() for line in Path("/proc/mounts").read_text().splitlines()]
    require(any(m[1:3] == ["/tmp", "tmpfs"] and
                {"noexec", "nosuid", "nodev", "rw"} <= set(m[3].split(",")) for m in mounts), "C02 tmpfs")
    cg = Path("/sys/fs/cgroup")
    quota, period = map(int, (cg / "cpu.max").read_text().split())
    require(quota == 2 * period, "C02 CPU")
    for key, limit in (("memory.max", 2**31), ("memory.swap.max", 0), ("pids.max", 128)):
        require(int((cg / key).read_text()) == limit, "C02 " + key)
    print("C01 lo only, route rows IPv4/IPv6", len(routes), len(routes6), "C02 controls OK", pid)


def validate(env):
    if env.get("AWS_ENDPOINT_URL") != ENDPOINT:
        raise ValueError
    if any((k.startswith("AWS_") and k not in ("AWS_EC2_METADATA_DISABLED", "AWS_ENDPOINT_URL"))
           or k.upper().endswith("_PROXY") for k in env):
        raise ValueError


def settings():
    env = dict(os.environ)
    validate(env)
    for key in ("AWS_PROFILE", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN",
                "AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_CONTAINER_CREDENTIALS_FULL_URI",
                "AWS_SHARED_CREDENTIALS_FILE", "AWS_CONFIG_FILE", "HTTPS_PROXY"):
        try:
            validate(dict(env, **{key: "synthetic"}))
        except ValueError:
            continue
        raise RuntimeError("C03 accepted")
    print("C03 rejected nine synthetic settings")
    for endpoint in (None, "", "https://localhost:9297", "http://127.0.0.1:9297",
                     "https://127.0.0.1:9298", ENDPOINT + "/other"):
        trial = env.copy()
        trial.pop("AWS_ENDPOINT_URL")
        if endpoint is not None:
            trial["AWS_ENDPOINT_URL"] = endpoint
        try:
            validate(trial)
        except ValueError:
            continue
        raise RuntimeError("C04 accepted")
    require(f"https://{probe.HOST}:{probe.PORT}" == ENDPOINT, "C04 target")
    print("C04 rejected six endpoint fixtures")


def rejected(case, section, context):
    date = datetime.datetime.now(datetime.UTC).strftime("%Y%m%dT%H%M%SZ")
    key = section["aws_access_key_id"]
    secret = section["aws_secret_access_key"]
    if case == "C06":
        key = key[:-1] + ("A" if key[-1] != "A" else "B")
    if case == "C07":
        secret = "synthetic-wrong-secret"
    headers, scope, names, sig = probe.sign(secret, date, section.get("aws_session_token", ""))
    if case == "C08":
        headers = {"content-type": headers["content-type"]}
    else:
        headers["authorization"] = (f"AWS4-HMAC-SHA256 Credential={key}/{scope}, "
                                    f"SignedHeaders={names}, Signature={sig}")
    conn = http.client.HTTPSConnection(probe.HOST, probe.PORT, timeout=3, context=context)
    try:
        conn.request("POST", "/", probe.BODY, headers)
        response = conn.getresponse()
        print(case, response.status)
        require(response.status in (400, 401, 403), case + " unexpected HTTP status")
        body = response.read(16384)
        try:
            code = ET.fromstring(body).findtext(".//{*}Code", "")
        except ET.ParseError:
            code = ""
        allowed = {"InvalidClientTokenId", "InvalidAccessKeyId", "SignatureDoesNotMatch",
                   "MissingAuthenticationToken", "UnrecognizedClientException", "InvalidSignatureException"}
        require(code in allowed, case + " unclassified response")
        print(case, code)
    finally:
        conn.close()


def run(mode):
    os.umask(0o077)
    boundary("self")
    settings()
    probe.check_fixture()
    home = Path("/tmp/session")
    home.mkdir(mode=0o700)
    folder = home / ".aws/emulator/9297"
    creds, ca = folder / "emulator_credentials", folder / "ca.pem"
    env = {k: os.environ[k] for k in ("HOME", "EMULATOR_TELEMETRY", "AWS_EC2_METADATA_DISABLED", "AWS_ENDPOINT_URL")}
    env["AWS_REGION"] = "eu-central-1"
    proc = subprocess.Popen([probe.BIN, "--telemetry", "off"], env=env,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        deadline = time.monotonic() + 30
        while not (creds.exists() and ca.exists()):
            require(proc.poll() is None and time.monotonic() < deadline, "startup")
            time.sleep(.05)
        for path in (creds, ca):
            require(path.resolve() == path and path.is_file() and path.stat().st_uid == 65532, "file")
        require(not creds.stat().st_mode & 0o077, "credential permissions")
        boundary(proc.pid)
        probe.identity(creds, ca)
        ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        ctx.load_verify_locations(cafile=str(ca))
        if mode in ("timeout", "interrupt"):
            print("C10 ready", flush=True)
            time.sleep(60)
            raise RuntimeError("C10 missing interruption")
        if mode == "repeat":
            print("C11 fresh session OK")
            return
        with patch.object(http.client, "HTTPSConnection") as fixture, redirect_stdout(io.StringIO()):
            fixture.return_value.getresponse.return_value.status = 302
            try:
                probe.identity(creds, ca)
            except RuntimeError as err:
                require(str(err) == "STS response" and fixture.call_count == 1 and
                        fixture.return_value.request.call_count == 1, "redirect")
            else:
                raise RuntimeError("redirect accepted")
        print("C04 mocked redirect rejected")
        conn = http.client.HTTPSConnection(probe.HOST, probe.PORT, timeout=3,
                                           context=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT))
        try:
            conn.connect()
            raise RuntimeError("C05 unexpected trust")
        except ssl.SSLCertVerificationError as err:
            print("C05 certificate rejected", err.verify_code)
        finally:
            conn.close()
        config = configparser.ConfigParser(interpolation=None)
        config.read(creds)
        for case in ("C06", "C07", "C08"):
            rejected(case, config["default"], ctx)
        probe.identity(creds, ca)
    finally:
        proc.terminate()
        require(proc.wait(timeout=5) == 0, "shutdown")
    boundary("self")
    start = time.monotonic()
    try:
        # Exercise the actual B2 request path after its on-disk inputs disappear.
        with patch.object(configparser, "ConfigParser", return_value=config), \
                patch.object(config, "read"), patch.object(ssl, "SSLContext", return_value=ctx), \
                patch.object(ctx, "load_verify_locations"):
            probe.identity(creds, ca)
        raise RuntimeError("C09 still connected")
    except ConnectionRefusedError:
        print("C09 refused in ms", round((time.monotonic() - start) * 1000, 3))
    require(not creds.exists() and not ca.exists(), "session files remain")


if __name__ == "__main__":
    try:
        run(sys.argv[1])
    except Exception as error:
        print("STOP", type(error).__name__, str(error) if type(error) is RuntimeError else "")
        sys.exit(1)
