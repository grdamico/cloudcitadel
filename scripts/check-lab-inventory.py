"""Check the lab's static region and the resource inventory from a mocked test plan."""

import json
import re
import sys
from collections import Counter
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
LAB = REPO / "infra/environments/lab"
NETWORK = REPO / "infra/modules/network"

EXPECTED_COUNTS = {
    "aws_vpc": 1,
    "aws_subnet": 6,
    "aws_internet_gateway": 1,
    "aws_route_table": 3,
    "aws_route": 1,
    "aws_route_table_association": 6,
    "aws_security_group": 3,
    "aws_default_security_group": 1,
    "aws_vpc_security_group_ingress_rule": 2,
    "aws_vpc_security_group_egress_rule": 2,
}


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def main():
    # The mock plan omits provider configuration. Check the lab's literal
    # default provider block in the canonical HCL format checked by fmt.
    source = (LAB / "main.tf").read_text()
    provider = re.search(r'^provider "aws" \{\n([^}]+)\n\}', source, re.MULTILINE)
    require(
        provider and re.search(r'^\s*region\s*=\s*"eu-central-1"\s*$', provider[1], re.MULTILINE),
        "LAB-REGION failed: expected the default AWS provider region eu-central-1.",
    )

    # Also check declarations, so count = 0 cannot conceal an added resource.
    require(
        not any(path for directory in (LAB, NETWORK) for path in directory.glob("*.tf.json")),
        "LAB-INVENTORY failed: Terraform JSON needs a separate declaration review.",
    )
    declarations = Counter(
        resource_type
        for directory in (LAB, NETWORK)
        for path in directory.glob("*.tf")
        for resource_type in re.findall(r'^resource "([^"]+)" "[^"]+" \{', path.read_text(), re.MULTILINE)
    )
    require(
        declarations == dict.fromkeys(EXPECTED_COUNTS, 1),
        f"LAB-INVENTORY failed: unexpected resource declarations {dict(declarations)}.",
    )

    plans = []
    summaries = []
    for line in sys.stdin:
        event = json.loads(line)
        if event["type"] == "test_plan" and event.get("@testrun") == "lab_wiring":
            plans.append(event["test_plan"])
        if event["type"] == "test_summary":
            summaries.append(event["test_summary"])
    require(
        len(plans) == 1 and len(summaries) == 1 and summaries[0]["status"] == "pass",
        "LAB-INVENTORY failed: expected a successful verbose JSON lab_wiring test plan.",
    )

    changes = plans[0]["resource_changes"]
    counts = Counter(item["type"] for item in changes)
    require(counts == EXPECTED_COUNTS, f"LAB-INVENTORY failed: unexpected resource counts {dict(counts)}.")
    require(
        all(item["mode"] == "managed" and item["change"]["actions"] == ["create"] for item in changes),
        "LAB-INVENTORY failed: expected only mock creates for managed resources.",
    )

    values = {item["address"]: item["change"]["after"] for item in changes}
    vpc = values.get("module.network.aws_vpc.this", {})
    require(
        vpc.get("cidr_block") == "10.50.0.0/22"
        and all(
            values.get(f'module.network.aws_subnet.this["{tier}-{suffix}"]', {}).get("availability_zone")
            == zone
            for tier in ("public", "private-app", "isolated-db")
            for suffix, zone in (("a", "eu-central-1a"), ("b", "eu-central-1b"))
        ),
        "LAB-INPUTS failed: the lab must pass the approved CIDR and two zones.",
    )
    print("LAB-REGION passed: eu-central-1")
    print("LAB-INVENTORY passed: 26 managed items, including the AWS-created default security group")
    print("LAB-INPUTS passed: 10.50.0.0/22 and eu-central-1a/eu-central-1b")


if __name__ == "__main__":
    main()
