"""Exercise the approved runtime images in disposable Compose projects."""

import gzip
import io
import json
import os
from pathlib import Path
import secrets
import subprocess
import tarfile
import tempfile
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[2]
BASE = "http://127.0.0.1:18080"
IMAGES = {"api": "cloudcitadel-m27-review-api:m2.7", "migrate": "cloudcitadel-m27-review-migrate:m2.7"}
IMAGE_IDS = {
    "api": "sha256:e38d3dc06f8832847aa6a3173e248920258541561f35aa3e5bc22012b3ed44fc",
    "migrate": "sha256:d65fa3afcc882d1858df96acbac4cbd3a4e35a72c878c8c82a333345b4edd2f0",
}
# Platform config digests from the exported archives scanned by Trivy.
CONFIG_IDS = {
    "api": "sha256:d99873f0ba3c74d3ee3b71ddfa450ab07053d7dd9d6c5be34bced846ab1a60c5",
    "migrate": "sha256:57088799192833ec0a4b9d3f0d26cba045ac7799e023bfd90f59a5a547c206a8",
}
POSTGRES_IDS = {
    "sha256:64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328",
    "sha256:71351f08f4be0e8675d0c8c35c7613b37a8e247e1a346e87ae06592cfa6e2b63",
}



def run(args, *, env=None, check=True, timeout=100):
    p = subprocess.run(args, cwd=ROOT, env=env, capture_output=True, timeout=timeout)
    if check and p.returncode:
        # Keep server-side diagnostics private. Commands read credentials from files.
        raise RuntimeError(f"{' '.join(args[:4])}: exit {p.returncode}")
    return p


def docker(*args):
    return run(["docker", *args]).stdout


def inventory():
    return tuple(sorted(docker(*args).splitlines()) for args in (
        ("ps", "-aq"), ("network", "ls", "-q"), ("volume", "ls", "-q"),
    ))


def wait(fn, timeout=20):
    end = time.monotonic() + timeout
    error = None
    while time.monotonic() < end:
        try:
            if fn():
                return
        except (AssertionError, OSError) as exc:
            error = exc
        time.sleep(.15)
    raise AssertionError(f"condition timed out: {error}")


def http(path, status, method="GET", data=None):
    req = urllib.request.Request(
        BASE + path, method=method,
        data=None if data is None else json.dumps(data).encode(),
        headers={"Content-Type": "application/json"} if data is not None else {},
    )
    try:
        r = urllib.request.urlopen(req, timeout=6)
    except urllib.error.HTTPError as e:
        r = e
    with r:
        content = r.read()
        assert r.code == status, (method, path, r.code, status)
        if status != 204:
            assert r.headers.get_content_type() == "application/json"
        else:
            assert not content
        return json.loads(content) if content else None, r.headers


class Stack:
    def __init__(self, work, failing=False):
        self.name = f"cloudcitadel-m28-{'failure' if failing else 'review'}-{secrets.token_hex(4)}"
        self.path = work / self.name
        self.path.mkdir()
        self.secrets = self.path / "secrets"
        self.env = os.environ | {"CLOUDCITADEL_LOCAL_SECRETS": str(self.secrets)}
        run(["bash", "scripts/local/setup.sh"], env=self.env)
        override = {"services": {name: {"image": image} for name, image in IMAGES.items()}}
        if failing:
            fixture = self.path / "fixture"
            fixture.mkdir()
            (fixture / "000001_test_failure.up.sql").write_text("SELECT 1 / 0;\n")
            (fixture / "000001_test_failure.down.sql").write_text("SELECT 1;\n")
            override["services"]["migrate"].update(
                entrypoint=["/migrate", "-source", "/fixture"],
                volumes=[f"{fixture}:/fixture:ro"],
            )
        path = self.path / "override.json"
        path.write_text(json.dumps(override))
        self.prefix = ["docker", "compose", "-p", self.name, "-f", "compose.yaml", "-f", str(path)]

    def call(self, *args, check=True):
        return run([*self.prefix, *args], env=self.env, check=check)

    def cid(self, service):
        return self.call("ps", "-aq", service).stdout.decode().strip()

    def inspect(self, service):
        return json.loads(docker("inspect", self.cid(service)))[0]

    def sql(self, stmt):
        return self.call("exec", "-T", "db", "psql", "-X", "-U", "registry_bootstrap",
                         "-d", "registry", "-Atqc", stmt).stdout.decode().strip()

    def client(self, stmt, dsn):
        snippet = 'PGPASSWORD=$(cat /run/secrets/app-password); export PGPASSWORD PGCONNECT_TIMEOUT=3; exec psql -X -w -v ON_ERROR_STOP=1 -At "$@"'
        return self.call("exec", "-T", "db", "sh", "-ec", snippet, "sh", dsn, "-c", stmt, check=False)

    def start(self):
        self.call("up", "--no-build", "--wait", "--wait-timeout", "90")

    def cleanup(self):
        self.call("down", "--volumes", "--timeout", "15")

    def assert_no_secrets(self, data):
        values = [(self.secrets / f"{role}-password").read_bytes().strip() for role in ("bootstrap", "app", "migrate")]
        for name in ("server.key", "ca.key"):
            values.extend((self.secrets / name).read_bytes().splitlines()[1:-1])
        assert all(value and value not in data for value in values), "generated secret detected"


def verify_isolation(stack):
    api, db, migrate = [stack.inspect(svc) for svc in ("api", "db", "migrate")]
    assert api["State"]["Health"]["Status"] == db["State"]["Health"]["Status"] == "healthy"
    assert db["State"]["StartedAt"] < migrate["State"]["StartedAt"] <= migrate["State"]["FinishedAt"] <= api["State"]["StartedAt"]
    assert migrate["State"]["ExitCode"] == 0
    for svc, info in (("api", api), ("migrate", migrate)):
        h = info["HostConfig"]
        assert info["Image"] in {IMAGE_IDS[svc], CONFIG_IDS[svc]}
        assert info["Config"]["User"] == "65532:65532"
        assert h["ReadonlyRootfs"] and not h["Privileged"] and "ALL" in h["CapDrop"]
        assert h["NetworkMode"] != "host" and any("no-new-privileges" in v for v in h["SecurityOpt"])
        expected = ["ca.crt", "app-url" if svc == "api" else "migrate-url"]
        assert sorted(Path(m["Destination"]).name for m in info["Mounts"]) == sorted(expected)
        assert all(not m["RW"] for m in info["Mounts"])
        assert not any(e.startswith("DATABASE_URL=") for e in info["Config"]["Env"])
    assert db["Image"] in POSTGRES_IDS
    assert set(api["NetworkSettings"]["Networks"]) == {stack.name + "_frontend", stack.name + "_backend"}
    for service in (db, migrate):
        assert set(service["NetworkSettings"]["Networks"]) == {stack.name + "_backend"}
        assert not any((service["NetworkSettings"]["Ports"] or {}).values())
    assert json.loads(docker("network", "inspect", stack.name + "_backend"))[0]["Internal"]
    assert api["NetworkSettings"]["Ports"] == {"18080/tcp": [{"HostIp": "127.0.0.1", "HostPort": "18080"}]}
    assert docker("top", stack.cid("api"), "-eo", "uid,pid,comm").splitlines()[1].split()[0] == b"65532"
    assert b'"uid":65532' in stack.call("logs", "--no-color", "migrate").stdout
    identity = stack.call("exec", "-T", "db", "sh", "-c",
                          'stat -c "%u %a" /run/cloudcitadel-tls/server.key; grep "^Uid:" /proc/1/status').stdout.splitlines()
    uid, mode = identity[0].split()
    assert uid != b"0" and mode == b"600" and identity[1].split()[1] == uid
    assert stack.sql("SHOW server_version_num") == "180007"
    print("PASS runtime image identities, UID, startup order, hardening, TCP bindings and network membership")


def verify_tls_roles(stack):
    assert http("/healthz", 200)[0]["status"] == "ok"
    assert http("/readyz", 200)[0]["status"] == "ready"
    assert int(stack.sql("SELECT count(*) FROM pg_stat_activity a JOIN pg_stat_ssl s USING(pid) WHERE a.application_name='cloudcitadel-api' AND s.ssl")) >= 1
    logs = stack.call("logs", "--no-color", "db").stdout
    assert any(b"application_name=cloudcitadel-migrate" in l and b"SSL enabled" in l for l in logs.splitlines())
    stack.call("cp", str(stack.secrets / "ca.crt"), "db:/tmp/cloudcitadel-ca.crt")
    trusted = "host=db dbname=registry user=registry_app sslmode=verify-full sslrootcert=/tmp/cloudcitadel-ca.crt"
    assert stack.client("SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid()", trusted).stdout.strip() == b"t"
    for opts, expected in (
        (trusted.replace("host=db", "host=wrong hostaddr=127.0.0.1"), b"does not match"),
        (trusted.replace("/tmp/cloudcitadel-ca.crt", "/run/cloudcitadel-tls/server.crt"), b"certificate verify failed"),
        ("host=db dbname=registry user=registry_app sslmode=disable", b"pg_hba.conf"),
    ):
        result = stack.client("SELECT 1", opts)
        assert result.returncode and expected in result.stderr.lower()
    assert stack.sql("SELECT count(*) FROM pg_roles WHERE rolname IN ('registry_app','registry_migrate') AND (rolsuper OR rolcreaterole OR rolcreatedb)") == "0"
    assert stack.sql("SELECT tableowner FROM pg_tables WHERE schemaname='public' AND tablename='schema_migrations'") == "registry_migrate"
    for stmt in (
        "CREATE TABLE forbidden_test(id int)", "ALTER TABLE services ADD COLUMN forbidden_test int",
        "DROP TABLE services", "SELECT * FROM schema_migrations", "UPDATE schema_migrations SET dirty=true",
        "CREATE ROLE forbidden_test", "CREATE DATABASE forbidden_test", "SELECT * FROM pg_authid",
    ):
        result = stack.client(stmt, trusted)
        assert result.returncode and (b"permission denied" in result.stderr or b"must be owner" in result.stderr), stmt
    print("PASS API and migration TLS, negative certificate/hostname/plaintext checks and eight privilege denials")


def verify_behavior(stack):
    path = "/api/v1/services"
    item = {"name": "m28-compose", "version": "1", "environment": "development", "status": "active", "owner": "testing"}
    first, headers = http(path, 201, "POST", item)
    loc = headers["Location"]
    assert http(loc, 200)[0]["id"] == first["id"]
    assert http(path, 409, "POST", item)[0]["error"]["code"] == "SERVICE_ALREADY_EXISTS"
    second, _ = http(path, 201, "POST", item | {"environment": "production"})
    saved = path + "/" + second["id"]
    page, _ = http(path + "?name=m28-compose&limit=1&offset=1", 200)
    assert page["pagination"] == {"limit": 1, "offset": 1, "total": 2} and page["items"][0]["id"] == first["id"]
    value, _ = http(loc, 200, "PATCH", {"status": "inactive", "description": None})
    assert value["owner"] == item["owner"] and value["status"] == "inactive" and value["description"] is None
    http(loc, 204, "DELETE")
    http(loc, 404)
    assert stack.sql("SELECT count(*) FROM services WHERE name='m28-compose' AND environment='development'") == "0"
    start = stack.inspect("api")["State"]["StartedAt"]
    db = stack.cid("db")
    docker("pause", db)
    try:
        http("/healthz", 200)
        http("/readyz", 503)
        assert http(saved, 503)[0]["error"]["code"] == "SERVICE_UNAVAILABLE"
    finally:
        docker("unpause", db)
    wait(lambda: http("/readyz", 200))
    http(saved, 200)
    assert stack.inspect("api")["State"]["StartedAt"] == start
    assert int(stack.sql("SELECT count(*) FROM pg_stat_activity WHERE application_name='cloudcitadel-api'")) >= 1
    stack.call("stop", "api")
    assert stack.inspect("api")["State"]["ExitCode"] == 0
    assert b"PostgreSQL connection pool closed" in stack.call("logs", "--no-color", "api").stdout
    wait(lambda: stack.sql("SELECT count(*) FROM pg_stat_activity WHERE application_name='cloudcitadel-api'") == "0")
    assert not run(["ss", "-H", "-ltn", "sport = :18080"]).stdout
    stack.assert_no_secrets(stack.call("logs", "--no-color").stdout)
    stack.call("down", "--timeout", "15")
    docker("volume", "inspect", stack.name + "_db-data")
    stack.start()
    wait(lambda: http("/readyz", 200))
    assert http(saved, 200)[0]["id"] == second["id"]
    stack.assert_no_secrets(stack.call("logs", "--no-color").stdout)
    print("PASS CRUD and filtered page, real outage and recovery, SIGTERM session drain and persistence")


def verify_image_contents(stack, work):
    for name, tag in IMAGES.items():
        archive_path = work / (name + ".tar")
        docker("image", "save", "-o", str(archive_path), tag)
        contents = set()
        with tarfile.open(archive_path) as archive:
            for member in archive:
                if not member.isfile():
                    continue
                raw = archive.extractfile(member).read()
                if raw[:2] == b"\x1f\x8b":
                    raw = gzip.decompress(raw)
                    with tarfile.open(fileobj=io.BytesIO(raw)) as layer:
                        contents.update(m.name.removeprefix("./") for m in layer)
                stack.assert_no_secrets(raw)
        assert name in contents and "bin/sh" not in contents
        assert not any(p.startswith(("src/", "usr/local/go/", "run/secrets/")) for p in contents)
        assert ("migrations/000001_create_services.up.sql" in contents) == (name == "migrate")
        archive_path.unlink()
    print("PASS exported runtime layers and logs contain no private test material")


def main():
    before = inventory()
    initial_8080 = run(["ss", "-H", "-ltn", "sport = :8080"]).stdout
    assert not run(["ss", "-H", "-ltn", "sport = :18080"]).stdout
    try:
        for name, tag in IMAGES.items():
            assert json.loads(docker("image", "inspect", tag))[0]["Id"] == IMAGE_IDS[name]
        with tempfile.TemporaryDirectory(prefix="cloudcitadel-m28-") as directory:
            work = Path(directory)
            stack = Stack(work)
            try:
                stack.start()
                verify_isolation(stack)
                verify_tls_roles(stack)
                verify_behavior(stack)
                verify_image_contents(stack, work)
            finally:
                stack.cleanup()
            failure = Stack(work, failing=True)
            try:
                result = failure.call("up", "--no-build", "--wait", "--wait-timeout", "90", check=False)
                assert result.returncode != 0
                assert failure.inspect("migrate")["State"]["ExitCode"] == 1
                assert failure.inspect("api")["State"]["Status"] == "created"
                assert failure.sql("SELECT version, dirty FROM schema_migrations") == "1|t"
                assert not run(["ss", "-H", "-ltn", "sport = :18080"]).stdout
                failure.assert_no_secrets(failure.call("logs", "--no-color").stdout)
                print("PASS fresh failed migration blocked API startup")
            finally:
                failure.cleanup()
    finally:
        assert inventory() == before, "Docker resource inventory changed"
        assert not run(["ss", "-H", "-ltn", "sport = :18080"]).stdout
        assert run(["ss", "-H", "-ltn", "sport = :8080"]).stdout == initial_8080
        print("PASS disposable Compose resources removed; TCP 18080 free, unrelated TCP 8080 unchanged")


if __name__ == "__main__":
    main()
