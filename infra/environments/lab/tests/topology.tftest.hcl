mock_provider "aws" {}

run "network_topology_and_security" {
  # The mock assigns resource IDs needed to verify cross-resource references.
  command = apply

  module {
    source = "../../modules/network"
  }

  variables {
    name               = "cloudcitadel-test"
    vpc_cidr           = "10.50.0.0/22"
    availability_zones = ["eu-central-1a", "eu-central-1b"]
  }

  assert {
    condition     = aws_vpc.this.cidr_block == "10.50.0.0/22" && aws_vpc.this.enable_dns_support && aws_vpc.this.enable_dns_hostnames
    error_message = "The VPC must have the approved CIDR and both DNS settings enabled."
  }

  assert {
    condition = { for name, subnet in aws_subnet.this : name => [subnet.cidr_block, subnet.availability_zone] } == {
      public-a      = ["10.50.0.0/26", "eu-central-1a"]
      public-b      = ["10.50.1.0/26", "eu-central-1b"]
      private-app-a = ["10.50.0.64/26", "eu-central-1a"]
      private-app-b = ["10.50.1.64/26", "eu-central-1b"]
      isolated-db-a = ["10.50.0.128/26", "eu-central-1a"]
      isolated-db-b = ["10.50.1.128/26", "eu-central-1b"]
    }
    error_message = "Exactly six subnets must match the disjoint ADR-003 /26 blocks and zone assignments."
  }

  assert {
    condition     = alltrue([for subnet in aws_subnet.this : !subnet.map_public_ip_on_launch && subnet.vpc_id == aws_vpc.this.id])
    error_message = "All subnets must belong to the lab VPC and disable public IP assignment."
  }

  assert {
    condition     = aws_internet_gateway.this.vpc_id == aws_vpc.this.id && toset(keys(aws_route_table.tier)) == toset(["public", "private-app", "isolated-db"])
    error_message = "The lab VPC must have an Internet Gateway and three dedicated route tables."
  }

  assert {
    condition     = alltrue([for table in aws_route_table.tier : table.vpc_id == aws_vpc.this.id && length(table.route) == 0])
    error_message = "The dedicated route tables must belong to the VPC and contain no inline routes."
  }

  assert {
    condition     = toset(keys(aws_route_table_association.subnet)) == toset(keys(aws_subnet.this))
    error_message = "Every subnet must have an explicit route table association."
  }

  assert {
    condition = alltrue([
      for name, tier in {
        public-a      = "public"
        public-b      = "public"
        private-app-a = "private-app"
        private-app-b = "private-app"
        isolated-db-a = "isolated-db"
        isolated-db-b = "isolated-db"
      } : aws_route_table_association.subnet[name].route_table_id == aws_route_table.tier[tier].id && aws_route_table_association.subnet[name].subnet_id == aws_subnet.this[name].id
    ])
    error_message = "Each subnet must be associated with its approved tier's route table."
  }

  assert {
    condition     = aws_route.public_ipv4.destination_cidr_block == "0.0.0.0/0" && aws_route.public_ipv4.route_table_id == aws_route_table.tier["public"].id && aws_route.public_ipv4.gateway_id == aws_internet_gateway.this.id
    error_message = "The public IPv4 default route must target the VPC Internet Gateway."
  }

  assert {
    condition     = toset(keys(aws_security_group.tier)) == toset(["sg-alb", "sg-app", "sg-db"]) && alltrue([for group in aws_security_group.tier : group.vpc_id == aws_vpc.this.id && length(group.ingress) == 0 && length(group.egress) == 0])
    error_message = "The VPC must have three dedicated groups with no inline rules."
  }

  assert {
    condition     = aws_default_security_group.this.vpc_id == aws_vpc.this.id && length(aws_default_security_group.this.ingress) == 0 && length(aws_default_security_group.this.egress) == 0
    error_message = "The adopted VPC default security group must have no ingress or egress rules."
  }

  assert {
    condition     = toset(keys(aws_vpc_security_group_ingress_rule.tier)) == toset(["alb-to-app", "app-to-db"]) && toset(keys(aws_vpc_security_group_egress_rule.tier)) == toset(["alb-to-app", "app-to-db"])
    error_message = "Exactly two standalone ingress rules and two standalone egress rules are required."
  }

  assert {
    condition = alltrue([
      for flow, expected in {
        alb-to-app = { source = "sg-alb", destination = "sg-app", port = 18080 }
        app-to-db  = { source = "sg-app", destination = "sg-db", port = 5432 }
        } : (
        aws_vpc_security_group_ingress_rule.tier[flow].security_group_id == aws_security_group.tier[expected.destination].id &&
        aws_vpc_security_group_ingress_rule.tier[flow].referenced_security_group_id == aws_security_group.tier[expected.source].id &&
        aws_vpc_security_group_egress_rule.tier[flow].security_group_id == aws_security_group.tier[expected.source].id &&
        aws_vpc_security_group_egress_rule.tier[flow].referenced_security_group_id == aws_security_group.tier[expected.destination].id &&
        alltrue([
          for rule in [
            aws_vpc_security_group_ingress_rule.tier[flow],
            aws_vpc_security_group_egress_rule.tier[flow],
          ] : rule.ip_protocol == "tcp" && rule.from_port == expected.port && rule.to_port == expected.port && rule.cidr_ipv4 == null && rule.cidr_ipv6 == null && rule.prefix_list_id == null
        ])
      )
    ])
    error_message = "Only the approved TCP flows may be declared, using matching ingress and egress group references."
  }
}
