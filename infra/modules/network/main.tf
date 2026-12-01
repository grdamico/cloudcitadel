locals {
  tiers = toset(["public", "private-app", "isolated-db"])

  # Each zone uses the first three /26 blocks of its own /24.
  subnets = {
    public-a      = { tier = "public", zone = 0, netnum = 0 }
    public-b      = { tier = "public", zone = 1, netnum = 4 }
    private-app-a = { tier = "private-app", zone = 0, netnum = 1 }
    private-app-b = { tier = "private-app", zone = 1, netnum = 5 }
    isolated-db-a = { tier = "isolated-db", zone = 0, netnum = 2 }
    isolated-db-b = { tier = "isolated-db", zone = 1, netnum = 6 }
  }
}

resource "aws_vpc" "this" {
  cidr_block           = var.vpc_cidr
  enable_dns_support   = true
  enable_dns_hostnames = true

  tags = merge(var.tags, { Name = var.name })
}

resource "aws_subnet" "this" {
  for_each = local.subnets

  vpc_id                  = aws_vpc.this.id
  availability_zone       = var.availability_zones[each.value.zone]
  cidr_block              = cidrsubnet(var.vpc_cidr, 4, each.value.netnum)
  map_public_ip_on_launch = false

  tags = merge(var.tags, { Name = "${var.name}-${each.key}" })
}

resource "aws_internet_gateway" "this" {
  vpc_id = aws_vpc.this.id

  tags = merge(var.tags, { Name = "${var.name}-igw" })
}

resource "aws_route_table" "tier" {
  for_each = local.tiers

  vpc_id = aws_vpc.this.id
  tags   = merge(var.tags, { Name = "${var.name}-${each.key}" })
}

resource "aws_route" "public_ipv4" {
  route_table_id         = aws_route_table.tier["public"].id
  destination_cidr_block = "0.0.0.0/0"
  gateway_id             = aws_internet_gateway.this.id
}

resource "aws_route_table_association" "subnet" {
  for_each = local.subnets

  subnet_id      = aws_subnet.this[each.key].id
  route_table_id = aws_route_table.tier[each.value.tier].id
}
