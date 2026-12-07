#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")" && pwd)
source "$root/validation-exit.sh"
umask 077
evidence=$(mktemp -d)
printf 'M2.8 Trivy evidence: %s\n' "$evidence"
cd "$evidence"

cleanup() {
    rm -f -- api.tar migrate.tar postgres.tar
}

scan() {
    base=https://github.com/aquasecurity/trivy/releases/download/v0.76.2
    curl -fsSLo checksums.txt "$base/trivy_0.76.2_checksums.txt"
    printf '%s\n' '802e4ac1418ed967cd3c4b901f4f71ca00b7363ede67778665a22d9f13f58c83  checksums.txt' | sha256sum -c
    curl -fsSLO "$base/trivy_0.76.2_Linux-64bit.tar.gz"
    awk '$2=="trivy_0.76.2_Linux-64bit.tar.gz"' checksums.txt | sha256sum -c
    tar -xzf trivy_0.76.2_Linux-64bit.tar.gz trivy

    local scanner=("./trivy" --cache-dir "$evidence/cache")
    "${scanner[@]}" image --no-progress --download-db-only
    "${scanner[@]}" image --no-progress --download-java-db-only
    "${scanner[@]}" --version > scanner-and-db.txt
    local entry name image
    for entry in api=cloudcitadel-m27-review-api:m2.7 migrate=cloudcitadel-m27-review-migrate:m2.7 postgres=postgres:18.7; do
        name=${entry%%=*}
        image=${entry#*=}
        date -u +%FT%TZ > "$name.started"
        docker image inspect "$image" --format '{{.Id}} {{.Os}}/{{.Architecture}} {{json .RepoDigests}}' > "$name.identity"
        docker image save -o "$name.tar" "$image"
        env -i PATH="$PATH" HOME="$evidence" "${scanner[@]}" image --input "$name.tar" --scanners vuln \
            --severity UNKNOWN,LOW,MEDIUM,HIGH,CRITICAL --ignorefile /dev/null --ignore-unfixed=false \
            --list-all-pkgs --skip-db-update --skip-java-db-update --offline-scan --format json --output "$name.json"
        rm -- "$name.tar"
    done
    python3 - <<'PY'
import csv
import json
from pathlib import Path
from collections import Counter

blocked = False
with Path("findings.tsv").open("w", newline="") as output:
    table = csv.writer(output, delimiter="\t")
    table.writerow(("image", "target", "id", "component", "installed", "fixed", "severity",
                    "fix_available", "source", "review"))
    for name in ("api", "migrate", "postgres"):
        data = json.loads(Path(name + ".json").read_text())
        counts = Counter()
        unfixed = 0
        for result in data["Results"]:
            for finding in result.get("Vulnerabilities", []):
                severity = finding["Severity"]
                fixed = finding.get("FixedVersion", "")
                counts[severity] += 1
                unfixed += not fixed
                status = (
                    "blocking - separate approval required"
                    if severity in ("CRITICAL", "HIGH")
                    else "pending human review" if severity == "UNKNOWN" else "reported"
                )
                table.writerow((
                    name, result["Target"], finding["VulnerabilityID"], finding["PkgName"],
                    finding["InstalledVersion"], fixed, severity, bool(fixed),
                    finding.get("DataSource", {}).get("URL", ""), status,
                ))
        print(name, dict(counts), "without a listed fix:", unfixed)
        blocked |= any(counts[level] for level in ("CRITICAL", "HIGH", "UNKNOWN"))
raise SystemExit(2 if blocked else 0)
PY
}

with_cleanup cleanup scan
