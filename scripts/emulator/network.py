"""E2. Review exact module plans and reconcile signed EC2 inventories."""
import json
from pathlib import Path
import shutil

from probe import require
import terraform_init as tf
import vpc

ROOT = "d09cc71006984479e268304e4e4e8f879ada9b2c91b3e2126ffeb5e37bd95e1d"
MODULE = "54642fdf8af9c60601d6dc44f89406a298a7d54d5b0e32dcfe1526a729819a59"
NAME = "cloudcitadel-lab"
TIERS = ("public", "private-app", "isolated-db")
GROUPS = ("sg-alb", "sg-app", "sg-db")
FLOWS = {
    "alb-to-app": ("sg-alb", "sg-app", "18080",
                   "ALB (sg-alb) to application (sg-app) over TCP 18080 for API requests and health checks"),
    "app-to-db": ("sg-app", "sg-db", "5432",
                  "Application (sg-app) to database (sg-db) over TCP 5432 for PostgreSQL connections"),
}
SUBNETS = {f"{tier}-{zone}": (tier, "eu-central-1"+zone, f"10.50.{i}.{64*j}/26")
           for i, zone in enumerate("ab") for j, tier in enumerate(TIERS)}
vpc.SETS.update(Subnets=("subnetSet", "subnetId"),
                InternetGateways=("internetGatewaySet", "internetGatewayId"),
                SecurityGroupRules=("securityGroupRuleSet", "securityGroupRuleId"))


def address(kind, key=None):
    return "module.network.aws_" + kind + (f'["{key}"]' if key else "")


def expected():
    names = {address("vpc.this"): NAME, address("internet_gateway.this"): NAME+"-igw",
             address("default_security_group.this"): None, address("route.public_ipv4"): None}
    for key in SUBNETS:
        names[address("subnet.this", key)] = NAME+"-"+key
        names[address("route_table_association.subnet", key)] = None
    for tier in TIERS:
        names[address("route_table.tier", tier)] = NAME+"-"+tier
    for group in GROUPS:
        names[address("security_group.tier", group)] = group
    for flow in FLOWS:
        for direction in ("ingress", "egress"):
            names[address(f"vpc_security_group_{direction}_rule.tier", flow)] = flow+"-"+direction
    return names


NAMES = expected()


def tags(name, rev):
    result = dict(Project="CloudCitadel", Environment="lab", ManagedBy="Terraform", Name=name)
    if rev == "v2":
        result["Revision"] = rev
    return result


def reviewed(g, env, action, rev):
    flags = ["-destroy"] if action == "delete" else []
    require(not g.PLAN.exists(), "stale plan")
    g.command(env, "plan", "-no-color", "-input=false", "-parallelism=1",
              "-detailed-exitcode", "-var=revision=" + rev, *flags,
              "-out=" + str(g.PLAN), expected=2)
    checksum = g.digest(g.PLAN.read_bytes())
    doc = json.loads(g.command(env, "show", "-json", str(g.PLAN)))
    rows = doc["resource_changes"]
    print("plan", action, rev, len(rows), "addresses")
    require(len(rows) == len(NAMES) == 26 and {r["address"] for r in rows} == NAMES.keys()
            and not doc.get("resource_drift"), "inventory or drift")
    for row in rows:
        key = row["address"]
        name = NAMES[key]
        change = row["change"]
        want = "no-op" if action == "update" and not name else action
        require(change["actions"] == [want], "plan action " + key)
        if name and action != "delete":
            after = change["after"]
            require(after["tags"] == tags(name, rev), "plan tags " + key)
            if action == "update":
                before = change["before"]
                require(all(before.get(k) == after.get(k) for k in before.keys() | after.keys()
                            if k not in ("tags", "tags_all")), "non-tag mutation " + key)
    print("exact 26 inventory and actions verified")
    return checksum


def verify(g, env, base, state, rev):
    items = vpc.delta(base, vpc.inventory(g, env))
    counts = {k: len(v) for k, v in items.items()}
    print("added", counts)
    require(counts == dict(Vpcs=1, Subnets=6, InternetGateways=1, RouteTables=4,
                           SecurityGroups=4, SecurityGroupRules=4, NetworkAcls=1), "EC2 inventory")
    vid = state[address("vpc.this")]["id"]

    def get(family, key):
        node = items[family][state[key]["id"]]
        name = NAMES[key]
        if name:
            pairs = node.findall("tagSet/item")
            require(len(pairs) == len(tags(name, rev)) and
                    {p.findtext("key"): p.findtext("value") for p in pairs} == tags(name, rev),
                    "tags " + key)
        if family not in ("InternetGateways", "SecurityGroupRules"):
            require(node.findtext("vpcId") == vid, "membership " + key)
        return node

    obj = get("Vpcs", address("vpc.this"))
    require(obj.findtext("cidrBlock") == vpc.CIDR and obj.findtext("state") == "available"
            and obj.findtext("instanceTenancy") == "default", "VPC attributes")
    for attr in ("enableDnsSupport", "enableDnsHostnames"):
        reply = vpc.describe(g, env, "VpcAttribute", VpcId=vid, Attribute=attr)
        require(reply.findtext("vpcId") == vid and reply.findtext(attr+"/value") == "true", attr)
    acl, = items["NetworkAcls"].values()
    require(acl.findtext("vpcId") == vid and acl.findtext("default") == "true", "ACL")
    igw = get("InternetGateways", address("internet_gateway.this"))
    attachments = igw.findall("attachmentSet/item")
    require(len(attachments) == 1 and attachments[0].findtext("vpcId") == vid and
            attachments[0].findtext("state") == "available", "gateway attachment")
    routes = {None: items["RouteTables"][state[address("vpc.this")]["main_route_table_id"]]}
    for tier in TIERS:
        routes[tier] = get("RouteTables", address("route_table.tier", tier))
    subnets = set()
    for tier, table in routes.items():
        rid = table.findtext("routeTableId")
        require(table.findtext("vpcId") == vid, "table VPC")
        wanted = [(vpc.CIDR, "local", "active")]
        if tier == "public":
            wanted.append(("0.0.0.0/0", igw.findtext("internetGatewayId"), "active"))
        actual = [(r.findtext("destinationCidrBlock"), r.findtext("gatewayId"), r.findtext("state"))
                  for r in table.findall("routeSet/item")]
        require(sorted(actual) == sorted(wanted), "route targets " + str(tier))
        links = table.findall("associationSet/item")
        if tier is None:
            require(len(links) == 1 and links[0].findtext("main") == "true", "main table")
            continue
        require(len(links) == 2, "tier associations")
        for key, (kind, az, cidr) in SUBNETS.items():
            if kind != tier:
                continue
            subnet = get("Subnets", address("subnet.this", key))
            sid = subnet.findtext("subnetId")
            require(subnet.findtext("availabilityZone") == az and subnet.findtext("cidrBlock") == cidr
                    and subnet.findtext("mapPublicIpOnLaunch") == "false", "subnet " + key)
            subnets.add(sid)
            require(any(a.findtext("subnetId") == sid and a.findtext("routeTableId") == rid and
                        a.findtext("routeTableAssociationId") ==
                        state[address("route_table_association.subnet", key)]["id"]
                        for a in links), "association " + key)
    require(len(subnets) == 6, "unique subnets")
    print("VPC, DNS, gateway, subnets, routes and associations verified")
    default = get("SecurityGroups", address("default_security_group.this"))
    require(default.findtext("groupName") == "default" and default.findtext("groupId") ==
            state[address("vpc.this")]["default_security_group_id"] and
            all(default.find(p) is not None and len(default.find(p)) == 0
                for p in ("ipPermissions", "ipPermissionsEgress")), "default group reconciliation")
    groups = {k: get("SecurityGroups", address("security_group.tier", k)) for k in GROUPS}
    for key, group in groups.items():
        require(group.findtext("groupName") == "cloudcitadel-"+key, "group name")
    for direction in ("ingress", "egress"):
        outbound = direction == "egress"
        path = "ipPermissionsEgress" if outbound else "ipPermissions"
        require(sum(len(x.findall(path+"/item")) for x in groups.values()) == 2, path)
        for flow, (src, dst, port, desc) in FLOWS.items():
            local, remote = (src, dst) if outbound else (dst, src)
            rule = get("SecurityGroupRules", address(f"vpc_security_group_{direction}_rule.tier", flow))
            peer = groups[remote].findtext("groupId")
            perm, = groups[local].findall(path+"/item")
            require(rule.findtext("groupId") == groups[local].findtext("groupId") and
                    rule.findtext("isEgress") == str(outbound).lower() and
                    rule.findtext("referencedGroupInfo/groupId") == peer and
                    rule.findtext("description") == desc and
                    len(perm.findall("groups/item")) == 1 and perm.findtext("groups/item/groupId") == peer
                    and not any(perm.findall(p+"/item") for p in ("ipRanges","ipv6Ranges","prefixListIds"))
                    and all(x.findtext("ipProtocol") == "tcp" and
                            x.findtext("fromPort") == x.findtext("toPort") == port for x in (perm, rule)),
                    "permission " + flow + direction)
    print("default SG, references, ports, descriptions, tags and exact rules verified")


def refresh(g, env, state):
    # Standalone rules and the route are added after their parent resources.
    require(not g.PLAN.exists(), "stale refresh plan")
    g.command(env, "plan", "-refresh-only", "-no-color", "-input=false", "-parallelism=1",
              "-detailed-exitcode", "-var=revision=v1", "-out=" + str(g.PLAN), expected=2)
    checksum = g.digest(g.PLAN.read_bytes())
    doc = json.loads(g.command(env, "show", "-json", str(g.PLAN)))
    require(not doc.get("resource_changes"), "refresh proposed managed changes")
    expected = {(address("default_security_group.this"), "tags"): (None, {}),
                (address("route_table.tier", "public"), "route"): ([], [{
                    "cidr_block": "0.0.0.0/0", "gateway_id": state[address("internet_gateway.this")]["id"]
                }])}
    for src, dst, port, desc in FLOWS.values():
        for group, direction, peer in ((src, "egress", dst), (dst, "ingress", src)):
            expected[address("security_group.tier", group), direction] = ([], [dict(
                cidr_blocks=[], ipv6_cidr_blocks=[], prefix_list_ids=[], description=desc,
                from_port=int(port), to_port=int(port), protocol="tcp", self=False,
                security_groups=[state[address("security_group.tier", peer)]["id"]])])
    actual = {}
    for row in doc.get("resource_drift", []):
        change = row["change"]
        require(change["actions"] == ["update"], "unexpected refresh action")
        before, after = change["before"], change["after"]
        for field in before.keys() | after.keys():
            if before.get(field) != after.get(field):
                value = after.get(field)
                if field == "route":
                    value = [{k: v for k, v in route.items() if v != ""} for route in value]
                actual[row["address"], field] = before.get(field), value
    require(actual == expected, "unexpected refresh delta")
    print("verified six state-only fields, no managed actions")
    g.apply(env, checksum)
    g.plan(env, "v1", None, "-refresh-only")


def lifecycle(env, g):
    fixture = Path("/network.tf")
    g.check_signature()
    g.preflight(env, fixture, ROOT)
    module = tf.HOME / "network"
    module.mkdir()
    for name in ("main", "outputs", "security", "variables", "versions"):
        source = Path("/module-" + name + ".tf")
        shutil.copyfile(source, module / (name + ".tf"))
    require(g.digest(b"".join(p.read_bytes() for p in sorted(module.glob("*.tf")))) == MODULE,
            "shared module digest")
    base = g.measure("baseline", vpc.inventory, g, env)
    g.measure("initialize", tf.initialize, env, fixture)
    ids = None
    for action, rev in (("create","v1"), ("update","v2"), ("update","v1"), ("delete","v1")):
        checksum = g.measure(action+"-plan", reviewed, g, env, action, rev)
        g.measure(action+"-apply", g.apply, env, checksum)
        addresses = g.command(env, "state", "list").decode().splitlines()
        if action == "delete":
            require(not addresses and not any(vpc.delta(base, vpc.inventory(g, env)).values()), "residue")
            g.measure("destroy-idempotency", g.plan, env, rev, None, "-destroy")
            break
        require(set(addresses) == NAMES.keys(), "managed inventory")
        doc = json.loads(g.measure("state", g.command, env, "show", "-json"))
        child, = doc["values"]["root_module"]["child_modules"]
        state = {r["address"]: r["values"] for r in child["resources"]}
        current = {k: v["id"] for k, v in state.items()}
        require(ids is None or ids == current, "identity changed")
        ids = current
        g.measure("discovery", verify, g, env, base, state, rev)
        if action == "create":
            g.measure("refresh", refresh, g, env, state)
        g.measure(rev+"-idempotency", g.plan, env, rev)
    require((tf.WORK / tf.LOCK).read_bytes() == (tf.FIXTURE / tf.LOCK).read_bytes(), "lock changed")
