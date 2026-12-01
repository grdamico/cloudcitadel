variable "name" {
  description = "Name prefix for the VPC, internet gateway, subnets, and route tables."
  type        = string
  nullable    = false
}

variable "vpc_cidr" {
  description = "Canonical IPv4 /22 CIDR for the VPC."
  type        = string
  nullable    = false

  validation {
    condition     = can(cidrnetmask(var.vpc_cidr)) && try(cidrsubnet(var.vpc_cidr, 0, 0) == var.vpc_cidr, false) && endswith(var.vpc_cidr, "/22")
    error_message = "vpc_cidr must be a canonical IPv4 /22 network."
  }
}

variable "availability_zones" {
  description = "Two distinct Availability Zone names in the AWS provider region."
  type        = list(string)
  nullable    = false

  validation {
    condition     = length(var.availability_zones) == 2 && alltrue([for zone in var.availability_zones : try(trimspace(zone) != "", false)]) && length(distinct(var.availability_zones)) == 2
    error_message = "Provide exactly two distinct, non-empty Availability Zone names."
  }
}

variable "tags" {
  description = "Additional tags for resources that support tags."
  type        = map(string)
  default     = {}
  nullable    = false
}
