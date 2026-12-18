terraform {
  required_version = "= 1.17.2"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "= 6.74.0"
    }
  }
  backend "local" {
    path = "/tmp/session/work/terraform.tfstate"
  }
}

provider "aws" {
  region = "eu-central-1"
  endpoints {
    sts = "https://127.0.0.1:9297"
    iam = "https://127.0.0.1:9297"
    ec2 = "https://127.0.0.1:9297"
  }
}

variable "revision" {
  type = string
  validation {
    condition     = contains(["v1", "v2"], var.revision)
    error_message = "Expected v1 or v2."
  }
}

resource "aws_internet_gateway" "compatibility" {
  tags = {
    Name        = "cloudcitadel-exp03-igw"
    Project     = "CloudCitadel"
    Environment = "emulator"
    ManagedBy   = "Terraform"
    Revision    = var.revision
  }
}
