locals {
  security_groups = {
    sg-alb = "Internal load balancer"
    sg-app = "Private application"
    sg-db  = "Isolated database"
  }

  tier_connections = {
    alb-to-app = {
      source      = "sg-alb"
      destination = "sg-app"
      port        = 18080
      description = "ALB (sg-alb) to application (sg-app) over TCP 18080 for API requests and health checks"
    }
    app-to-db = {
      source      = "sg-app"
      destination = "sg-db"
      port        = 5432
      description = "Application (sg-app) to database (sg-db) over TCP 5432 for PostgreSQL connections"
    }
  }
}

resource "aws_default_security_group" "this" {
  vpc_id  = aws_vpc.this.id
  ingress = []
  egress  = []
}

resource "aws_security_group" "tier" {
  for_each = local.security_groups

  name        = "cloudcitadel-${each.key}"
  description = each.value
  vpc_id      = aws_vpc.this.id

  tags = merge(var.tags, { Name = each.key })
}

resource "aws_vpc_security_group_egress_rule" "tier" {
  for_each = local.tier_connections

  description                  = each.value.description
  security_group_id            = aws_security_group.tier[each.value.source].id
  referenced_security_group_id = aws_security_group.tier[each.value.destination].id
  ip_protocol                  = "tcp"
  from_port                    = each.value.port
  to_port                      = each.value.port

  tags = merge(var.tags, { Name = "${each.key}-egress" })
}

resource "aws_vpc_security_group_ingress_rule" "tier" {
  for_each = local.tier_connections

  description                  = each.value.description
  security_group_id            = aws_security_group.tier[each.value.destination].id
  referenced_security_group_id = aws_security_group.tier[each.value.source].id
  ip_protocol                  = "tcp"
  from_port                    = each.value.port
  to_port                      = each.value.port

  tags = merge(var.tags, { Name = "${each.key}-ingress" })
}
