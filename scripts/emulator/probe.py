"""One local STS request. No SDK, redirects, proxy or credential chain."""
import configparser
import datetime
import hashlib
import hmac
import http.client
import os
from pathlib import Path
import re
import ssl
import stat
import subprocess
import sys
import time
import xml.etree.ElementTree as ET

HOST = "127.0.0.1"
PORT = 9297
BODY = b"Action=GetCallerIdentity&Version=2011-06-15"
BIN = "/opt/aws-emulator/bin/aws-emulator"
COMMIT = "2a20f83e32fec589daf360f3642fca417d01704f"


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def sign(secret, timestamp, token=""):
    headers = {"content-type": "application/x-www-form-urlencoded",
               "host": f"{HOST}:{PORT}", "x-amz-date": timestamp}
    if token:
        headers["x-amz-security-token"] = token
    names = ";".join(sorted(headers))
    fields = "".join(f"{k}:{headers[k]}\n" for k in sorted(headers))
    canonical = "\n".join(("POST", "/", "", fields, names, hashlib.sha256(BODY).hexdigest()))
    parts = (timestamp[:8], "eu-central-1", "sts", "aws4_request")
    scope = "/".join(parts)
    digest = hashlib.sha256(canonical.encode()).hexdigest()
    message = f"AWS4-HMAC-SHA256\n{timestamp}\n{scope}\n{digest}"
    key = ("AWS4" + secret).encode()
    for part in parts:
        key = hmac.digest(key, part.encode(), "sha256")
    signature = hmac.digest(key, message.encode(), "sha256").hex()
    return headers, scope, names, signature


def check_fixture():
    # curl 8.5.0 --aws-sigv4 aws:amz:eu-central-1:sts, fixed date and Host.
    expected = "595f506bda741535caa501b88d234b627643095a4986787b8e530445eaa19b2f"
    require(sign("synthetic", "20261216T000000Z")[-1] == expected, "signer fixture")


def identity(credentials, ca):
    config = configparser.ConfigParser(interpolation=None)
    config.read(credentials)
    section = config["default"]
    timestamp = datetime.datetime.now(datetime.UTC).strftime("%Y%m%dT%H%M%SZ")
    headers, scope, names, signature = sign(
        section["aws_secret_access_key"], timestamp, section.get("aws_session_token", ""))
    headers["authorization"] = (f"AWS4-HMAC-SHA256 Credential={section['aws_access_key_id']}/{scope}, "
                                f"SignedHeaders={names}, Signature={signature}")
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    context.load_verify_locations(cafile=str(ca))
    conn = http.client.HTTPSConnection(HOST, PORT, timeout=3, context=context)
    try:
        conn.connect()
        print("verified", conn.sock.version(), flush=True)
        conn.request("POST", "/", BODY, headers)
        response = conn.getresponse()
        print("STS status", response.status, flush=True)
        require(response.status == 200, "STS response")
        root = ET.fromstring(response.read(16384))
        result = root.find("{*}GetCallerIdentityResult")
        require(root.tag.endswith("GetCallerIdentityResponse") and result is not None, "STS XML")
        account = result.findtext("{*}Account", "")
        arn = result.findtext("{*}Arn", "")
        require(re.fullmatch(r"[0-9]{12}", account) and result.findtext("{*}UserId")
                and arn.startswith(("arn:aws:iam::", "arn:aws:sts::"))
                and arn.split(":")[4] == account, "STS identity")
    finally:
        conn.close()


def main():
    check_fixture()
    require(sys.version_info[:3] == (3, 13, 18)
            and "VERSION_CODENAME=bookworm" in Path("/etc/os-release").read_text(), "base")
    require(os.getuid() == 65532 and os.environ["HOME"] == "/tmp/session", "user")
    home = Path.home()
    home.mkdir(mode=0o700)
    env = {"HOME": str(home), "EMULATOR_TELEMETRY": "off", "AWS_EC2_METADATA_DISABLED": "true",
           "AWS_REGION": "eu-central-1", "AWS_ENDPOINT_URL": f"https://{HOST}:{PORT}"}
    version = subprocess.run([BIN, "-v"], capture_output=True, timeout=10, env=env, text=True)
    info = version.stdout + version.stderr
    print("base and fixture OK; version fields", re.findall(r"1\.0\.\d+|[0-9a-f]{7,40}|2026-\d\d-\d\d", info)[:5], flush=True)
    require(version.returncode == 0 and COMMIT in info and re.search(r"1\.0\.1285\b", info), "build")
    folder = home / ".aws/emulator/9297"
    credentials, ca = folder / "emulator_credentials", folder / "ca.pem"
    start = time.monotonic()
    proc = subprocess.Popen([BIN, "--telemetry", "off"], env=env,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        while time.monotonic() - start < 30:
            require(proc.poll() is None, "early exit")
            if credentials.exists() and ca.exists():
                for path in (credentials, ca):
                    meta = path.lstat()
                    require(stat.S_ISREG(meta.st_mode) and meta.st_uid == os.getuid()
                            and path.resolve() == path, "session path")
                require(not credentials.stat().st_mode & 0o077, "credential permissions")
                try:
                    identity(credentials, ca)
                except ConnectionRefusedError:
                    pass
                else:
                    print(f"identity OK; ready after {time.monotonic()-start:.3f}s", flush=True)
                    break
            time.sleep(0.1)
        else:
            raise TimeoutError
    finally:
        proc.terminate()
        try:
            code = proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
            raise
        print("shutdown", code, flush=True)
    require(code == 0, "shutdown")


if __name__ == "__main__":
    os.umask(0o077)
    try:
        main()
    except Exception as error:
        print("bootstrap failed", type(error).__name__, "line", error.__traceback__.tb_lineno,
              str(error) if type(error) is RuntimeError else "", flush=True)
        sys.exit(1)
    finally:
        cg = Path("/sys/fs/cgroup")
        print("peak bytes", (cg / "memory.peak").read_text().strip(),
              (cg / "cpu.stat").read_text().splitlines()[0])
