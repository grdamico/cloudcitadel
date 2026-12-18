"""Phase E1. Run inside the approved offline lifecycle container only."""
import json
from pathlib import Path
import re
from urllib.parse import urlencode

from probe import require
import terraform_init as tf

HASH = "4bc01aedc171b92bba093835c2eaebd7410301c025f6d2523266c495b91b71d7"
ADDRESS = "aws_vpc.compatibility"
CIDR = "10.50.0.0/22"
SETS = {
    "Vpcs": ("vpcSet", "vpcId"),
    "SecurityGroups": ("securityGroupInfo", "groupId"),
    "RouteTables": ("routeTableSet", "routeTableId"),
    "NetworkAcls": ("networkAclSet", "networkAclId"),
}


def tags(rev):
    return dict(Name="cloudcitadel-exp03-vpc", Project="CloudCitadel",
                Environment="emulator", ManagedBy="Terraform", Revision=rev)


def describe(g, env, family, **params):
    action = "Describe" + family
    body = urlencode(dict(Action=action, Version="2016-11-15", **params)).encode()
    root = g.query(env, body, action)
    for node in root.iter():
        node.tag = node.tag.split("}")[-1]
    return root


def inventory(g, env):
    result = {}
    for family, (name, key) in SETS.items():
        group = describe(g, env, family).find(name)
        require(group is not None, "missing " + name)
        items = {x.findtext(key): x for x in group}
        require(len(items) == len(group) and all(items), "inventory identifiers")
        result[family] = items
    print("counts", {k: len(v) for k, v in result.items()})
    return result


def canonical(node):
    return node.tag, node.text or "", sorted(map(canonical, node))


def delta(base, current):
    added = {}
    for family, items in current.items():
        require(all(k in items and canonical(v) == canonical(items[k])
                    for k, v in base[family].items()), "baseline changed " + family)
        added[family] = {k: v for k, v in items.items() if k not in base[family]}
    return added


def verify(g, env, base, values, rev):
    changes = delta(base, inventory(g, env))
    vid = values["id"]
    require(re.fullmatch(r"vpc-[0-9a-f]{8}([0-9a-f]{9})?", vid)
            and set(changes["Vpcs"]) == {vid}, "VPC identity")
    vpc = changes["Vpcs"][vid]
    pairs = vpc.findall("tagSet/item")
    observed = {x.findtext("key"): x.findtext("value") for x in pairs}
    attrs = [vpc.findtext(k) for k in ("cidrBlock", "instanceTenancy", "state")]
    print("VPC", vid, attrs, "tags match", observed == tags(rev))
    dns = []
    for key in ("enableDnsSupport", "enableDnsHostnames"):
        reply = describe(g, env, "VpcAttribute", VpcId=vid, Attribute=key)
        dns.append((reply.findtext("vpcId"), reply.findtext(key + "/value")))
    print("DNS", dns)
    for family in ("SecurityGroups", "RouteTables", "NetworkAcls"):
        for key, item in changes[family].items():
            print(family, key, item.findtext("vpcId"), item.findtext("groupName"),
                  item.findtext("associationSet/item/main"), item.findtext("default"))
            for path in ("ipPermissions", "ipPermissionsEgress", "routeSet", "entrySet"):
                for entry in item.findall(path + "/item"):
                    print(path, [(x.tag, x.text) for x in entry.iter() if x.tag in
                                 ("ipProtocol", "groupId", "cidrIp", "fromPort", "toPort",
                                  "destinationCidrBlock", "gatewayId", "state", "ruleNumber",
                                  "protocol", "ruleAction", "egress", "cidrBlock")])
    require(attrs == [CIDR, "default", "available"] and observed == tags(rev)
            and len(pairs) == len(observed), "VPC attributes")
    require(dns == [(vid, "true")]*2, "VPC DNS")
    for family, field, path, expected in (
            ("SecurityGroups", "default_security_group_id", "groupName", "default"),
            ("RouteTables", "main_route_table_id", "associationSet/item/main", "true"),
            ("NetworkAcls", "default_network_acl_id", "default", "true")):
        items = changes[family]
        require(len(items) == 1, "implicit count " + family)
        key, item = next(iter(items.items()))
        require(item.findtext("vpcId") == vid and item.findtext(path) == expected
                and values[field] == key, "implicit relationship " + family)
    return {f: set(items) for f, items in changes.items()}


def reviewed(g, env, action, rev):
    flags = ["-destroy"] if action == "delete" else []
    require(not g.PLAN.exists(), "stale plan")
    g.command(env, "plan", "-no-color", "-input=false", "-parallelism=1",
              "-detailed-exitcode", "-var=revision=" + rev, *flags,
              "-out=" + str(g.PLAN), expected=2)
    checksum = g.digest(g.PLAN.read_bytes())
    doc = json.loads(g.command(env, "show", "-json", str(g.PLAN)))
    rows = doc["resource_changes"]
    require(len(rows) == 1 and rows[0]["address"] == ADDRESS and not doc.get("resource_drift"),
            "unexpected inventory or drift")
    change = rows[0]["change"]
    require(change["actions"] == [action], "unexpected action")
    if action != "delete":
        after = change["after"]
        require(after["cidr_block"] == CIDR and after["instance_tenancy"] == "default"
                and after["enable_dns_support"] and after["enable_dns_hostnames"]
                and after["tags"] == tags(rev), "planned VPC")
    if action == "update":
        before = change["before"]
        require(before["tags"] == tags("v1") and all(before.get(k) == after.get(k)
                for k in before.keys() | after.keys() if k not in ("tags", "tags_all")),
                "non-tag mutation")
    print("reviewed", ADDRESS, action)
    return checksum


def lifecycle(env, g):
    fixture = Path("/vpc.tf")
    g.check_signature()
    g.preflight(env, fixture, HASH)
    base = g.measure("baseline", inventory, g, env)
    require(all(v.findtext("cidrBlock") != CIDR for v in base["Vpcs"].values()), "existing CIDR")
    g.measure("initialize", tf.initialize, env, fixture)
    previous = None
    for action, rev in (("create", "v1"), ("update", "v2"), ("delete", "v2")):
        checksum = g.measure(action+"-plan", reviewed, g, env, action, rev)
        g.measure(action+"-apply", g.apply, env, checksum)
        addresses = g.command(env, "state", "list").decode().splitlines()
        if action == "delete":
            require(not addresses and not any(delta(base, inventory(g, env)).values()), "residue")
            g.measure("destroy-idempotency", g.plan, env, rev, None, "-destroy")
            break
        require(addresses == [ADDRESS], "managed inventory")
        state = json.loads(g.measure("state", g.command, env, "show", "-json"))
        values = state["values"]["root_module"]["resources"][0]["values"]
        current = g.measure("discovery", verify, g, env, base, values, rev)
        require(previous is None or previous == current, "identity changed")
        previous = current
        if action == "create":
            g.measure("refresh", g.plan, env, rev, None, "-refresh-only")
        g.measure(rev+"-idempotency", g.plan, env, rev)
    require((tf.WORK / tf.LOCK).read_bytes() == (tf.FIXTURE / tf.LOCK).read_bytes(), "lock changed")
