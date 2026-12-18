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

data "aws_caller_identity" "session" {}
