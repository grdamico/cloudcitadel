output "vpc_id" {
  description = "ID of the network VPC."
  value       = aws_vpc.this.id
}

output "subnet_ids" {
  description = "Subnet IDs keyed by subnet name."
  value       = { for name, subnet in aws_subnet.this : name => subnet.id }
}

output "route_table_ids" {
  description = "Dedicated route table IDs keyed by tier."
  value       = { for tier, table in aws_route_table.tier : tier => table.id }
}

output "security_group_ids" {
  description = "Security group IDs keyed by group name."
  value       = { for name, group in aws_security_group.tier : name => group.id }
}
