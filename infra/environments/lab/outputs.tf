output "vpc_id" {
  description = "ID of the network VPC."
  value       = module.network.vpc_id
}

output "subnet_ids" {
  description = "Subnet IDs keyed by subnet name."
  value       = module.network.subnet_ids
}

output "route_table_ids" {
  description = "Dedicated route table IDs keyed by tier."
  value       = module.network.route_table_ids
}

output "security_group_ids" {
  description = "Security group IDs keyed by group name."
  value       = module.network.security_group_ids
}
