"""One detached Internet Gateway. Run only inside the EXP03 offline image."""
import configparser
import datetime
import hashlib
import hmac
import http.client
import json
from pathlib import Path
import re
import shutil
import ssl
import subprocess
import sys
import threading
import time
import xml.etree.ElementTree as ET

sys.path.insert(0, "/")
import probe
import terraform_init as tf
from probe import require

ADDRESS = "aws_internet_gateway.compatibility"
QUERY = b"Action=DescribeInternetGateways&Version=2016-11-15"
CG = Path("/sys/fs/cgroup")
PLAN = tf.WORK / "reviewed.plan"
FIXTURE_HASH = "2d89f650d3008f4fd0068bfc500d26a4044c2419cc255419b49db0c03788d26d"


def tags(revision):
    return dict(Name="cloudcitadel-exp03-igw", Project="CloudCitadel",
                Environment="emulator", ManagedBy="Terraform", Revision=revision)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def signed_query(secret, stamp, token="", payload=QUERY):
    fields = {"host": "127.0.0.1:9297", "content-type": "application/x-www-form-urlencoded",
              "x-amz-date": stamp}
    if token:
        fields["x-amz-security-token"] = token
    names = ";".join(sorted(fields))
    headers = "".join(f"{key}:{fields[key]}\n" for key in sorted(fields))
    canonical = f"POST\n/\n\n{headers}\n{names}\n{digest(payload)}"
    scope = stamp[:8] + "/eu-central-1/ec2/aws4_request"
    key = ("AWS4" + secret).encode()
    for part in scope.split("/"):
        key = hmac.digest(key, part.encode(), "sha256")
    message = f"AWS4-HMAC-SHA256\n{stamp}\n{scope}\n{digest(canonical.encode())}"
    return fields, scope, names, hmac.digest(key, message.encode(), "sha256").hex()


def check_signature():
    # Separate fixed, literal request and manual RFC 2104 pads for this short test key.
    def mac(key, data):
        block = key.ljust(64, b"\0")
        inner = hashlib.sha256(bytes(x ^ 0x36 for x in block) + data).digest()
        return hashlib.sha256(bytes(x ^ 0x5c for x in block) + inner).digest()

    payload = b"Action=DescribeInternetGateways&Version=2016-11-15"
    request = (b"POST\n/\n\ncontent-type:application/x-www-form-urlencoded\n"
               b"host:127.0.0.1:9297\nx-amz-date:20261216T000000Z\n\n"
               b"content-type;host;x-amz-date\n" + hashlib.sha256(payload).hexdigest().encode())
    message = (b"AWS4-HMAC-SHA256\n20261216T000000Z\n20261216/eu-central-1/ec2/aws4_request\n"
               + hashlib.sha256(request).hexdigest().encode())
    key = mac(mac(mac(mac(b"AWS4fixture", b"20261216"), b"eu-central-1"), b"ec2"), b"aws4_request")
    require(signed_query("fixture", "20261216T000000Z")[-1] == mac(key, message).hex(), "EC2 fixture")


def query(env, payload, action):
    cfg = configparser.ConfigParser(interpolation=None)
    cfg.read(env["AWS_SHARED_CREDENTIALS_FILE"])
    session = cfg["default"]
    stamp = datetime.datetime.now(datetime.UTC).strftime("%Y%m%dT%H%M%SZ")
    headers, scope, names, sig = signed_query(session["aws_secret_access_key"], stamp,
                                              session.get("aws_session_token", ""), payload)
    headers["authorization"] = (f"AWS4-HMAC-SHA256 Credential={session['aws_access_key_id']}/{scope}, "
                                f"SignedHeaders={names}, Signature={sig}")
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    context.load_verify_locations(cafile=env["AWS_CA_BUNDLE"])
    conn = http.client.HTTPSConnection(probe.HOST, probe.PORT, timeout=3, context=context)
    try:
        conn.request("POST", "/", payload, headers)
        reply = conn.getresponse()
        print(action, "HTTP", reply.status)
        require(reply.status == 200, "EC2 API response")
        root = ET.fromstring(reply.read(262144))
    finally:
        conn.close()
    require(root.tag.split("}")[-1] == action + "Response"
            and not root.findtext("{*}nextToken"), "EC2 unexpected response or pagination")
    return root


def inventory(env):
    root = query(env, QUERY, "DescribeInternetGateways")
    group = root.find("{*}internetGatewaySet")
    require(group is not None, "EC2 missing inventory")
    items = {}
    for item in group:
        gid = item.findtext("{*}internetGatewayId", "")
        require(re.fullmatch("igw-[0-9a-f]{8}([0-9a-f]{9})?", gid) and gid not in items, "gateway ID")
        pairs = item.findall("{*}tagSet/{*}item")
        values = {t.findtext("{*}key"): t.findtext("{*}value") for t in pairs}
        require(len(values) == len(pairs), "duplicate tags")
        items[gid] = (values, item.find("{*}attachmentSet"))
    return items


def verify(env, baseline, gid, revision):
    items = inventory(env)
    require(set(items) == baseline | {gid}, "unexpected gateway count")
    observed, attachments = items[gid]
    require(observed == tags(revision), "EC2 tag mismatch")
    require(attachments is not None and len(attachments) == 0, "EC2 attachment set")
    print("verified detached gateway", gid, revision, "exact tags")


def measure(label, function, *args):
    def cpu():
        return int((CG / "cpu.stat").read_text().split()[1])

    start = time.monotonic()
    initial = cpu()
    stop = threading.Event()
    peaks = [0, 0]

    def sample():
        while True:
            peaks[0] = max(peaks[0], int((CG / "memory.current").read_text()))
            peaks[1] = max(peaks[1], shutil.disk_usage("/tmp").used)
            if stop.wait(.2):
                return

    thread = threading.Thread(target=sample)
    thread.start()
    try:
        return function(*args)
    finally:
        stop.set()
        thread.join()
        print(label, "seconds", round(time.monotonic()-start, 3), "cpu_us", cpu()-initial,
              "sample_bytes", *peaks)


def command(env, *args, expected=0):
    result = subprocess.run(["/opt/terraform/terraform", *args], env=env, cwd=tf.WORK,
                            capture_output=True, timeout=120 if args[0] == "apply" else 90)
    if result.returncode != expected:
        msg = (result.stdout + result.stderr).lower()
        hints = ("permission denied", "certificate", "invalidclienttokenid", "signaturedoesnotmatch",
                 "timeout", "waiting for", "no space left", "unsupported", "not implemented",
                 "plugin", "invalidinternetgatewayid", "connection refused", "killed")
        print(args[0], "unexpected exit", result.returncode, [h for h in hints if h.encode() in msg])
        for pattern in (rb"operation error EC2: ([A-Za-z]+)", rb"api error ([A-Za-z.]+):",
                        rb"StatusCode: ([0-9]+)", rb"Still [a-z]+.*?([0-9]+s) elapsed"):
            print("diagnostic", re.findall(pattern, result.stdout + result.stderr)[:12])
        raise RuntimeError("Terraform command")
    return result.stdout


def plan(env, revision, action=None, *flags):
    args = ["plan", "-no-color", "-input=false", "-parallelism=1", "-detailed-exitcode",
            "-var=revision=" + revision, *flags]
    if not action:
        command(env, *args)
        print("no changes", revision, flags)
        return
    require(not PLAN.exists(), "stale plan")
    command(env, *args, "-out=" + str(PLAN), expected=2)
    checksum = digest(PLAN.read_bytes())
    doc = json.loads(command(env, "show", "-json", str(PLAN)))
    changes = doc["resource_changes"]
    require(len(changes) == 1 and changes[0]["address"] == ADDRESS and not doc.get("resource_drift"),
            "unexpected plan inventory or drift")
    change = changes[0]["change"]
    require(change["actions"] == [action], "unexpected action")
    if action != "delete":
        after = change["after"]
        require(after["tags"] == tags(revision) and not after.get("vpc_id"), "planned attributes")
    if action == "update":
        before = change["before"]
        require(before["tags"] == tags("v1") and
                all(before.get(k) == after.get(k) for k in before.keys() | after.keys()
                    if k not in ("tags", "tags_all")), "non-tag mutation")
    require(digest(PLAN.read_bytes()) == checksum, "changed plan")
    print("reviewed one", action, "digest unchanged")
    return checksum


def apply(env, checksum):
    require(digest(PLAN.read_bytes()) == checksum, "plan integrity")
    command(env, "apply", "-no-color", "-input=false", "-parallelism=1", str(PLAN))
    PLAN.unlink()


def state(env, revision):
    require(command(env, "state", "list").decode().splitlines() == [ADDRESS], "state inventory")
    values = json.loads(command(env, "show", "-json"))["values"]["root_module"]["resources"][0]["values"]
    require(values["tags"] == tags(revision) and not values.get("vpc_id"), "state attributes")
    return values["id"]


def preflight(env, fixture, expected_hash=FIXTURE_HASH):
    require(env.get("AWS_ENDPOINT_URL") == tf.phase_c.ENDPOINT, "endpoint")
    text = fixture.read_text()
    require('backend "local"' in text, "backend")
    require('source  = "hashicorp/aws"' in text, "provider")
    for service in ("sts", "iam", "ec2"):
        require(re.search(rf'^    {service} = "{re.escape(tf.phase_c.ENDPOINT)}"$', text, re.M), "endpoint")
    require(digest(fixture.read_bytes()) == expected_hash, "fixture digest")
    tf.fresh()


def lifecycle(env):
    check_signature()
    fixture = Path("/main.tf")
    preflight(env, fixture)
    measure("initialize", tf.initialize, env, fixture)
    initial = inventory(env)
    require(all(t.get("Name") != tags("v1")["Name"] for t, _ in initial.values()), "pre-existing fixture")
    print("baseline gateway count", len(initial))
    baseline = set(initial)
    gid = None
    for action, rev in (("create", "v1"), ("update", "v2")):
        checksum = measure(action+"-plan", plan, env, rev, action)
        measure(action+"-apply", apply, env, checksum)
        current = measure(action+"-state", state, env, rev)
        require(gid is None or gid == current, "gateway replaced")
        gid = current
        verify(env, baseline, gid, rev)
        if action == "create":
            measure("refresh", plan, env, rev, None, "-refresh-only")
        measure(rev+"-idempotency", plan, env, rev)
        verify(env, baseline, gid, rev)
    checksum = measure("destroy-plan", plan, env, "v2", "delete", "-destroy")
    measure("destroy-apply", apply, env, checksum)
    require(not command(env, "state", "list").strip(), "nonempty state")
    require(set(inventory(env)) == baseline and gid not in baseline, "gateway remains")
    measure("destroy-idempotency", plan, env, "v2", None, "-destroy")
    require((tf.WORK / tf.LOCK).read_bytes() == (tf.FIXTURE / tf.LOCK).read_bytes(), "lock changed")
    print("state empty, gateway absent, lock unchanged")


try:
    start = time.monotonic()
    if len(sys.argv) == 1:
        tf.main(lifecycle)
    elif sys.argv[1] == "network":
        import network
        tf.main(lambda env: network.lifecycle(env, sys.modules[__name__]))
    elif sys.argv[1] == "vpc":
        import vpc
        tf.main(lambda env: vpc.lifecycle(env, sys.modules[__name__]))
    else:
        import negative
        negative.run(sys.argv[1], preflight)
    print("session seconds", round(time.monotonic() - start, 3))
except Exception as error:
    print("STOP", type(error).__name__, str(error) if type(error) is RuntimeError else "")
    sys.exit(1)
finally:
    print("memory events", (CG / "memory.events").read_text().split())
