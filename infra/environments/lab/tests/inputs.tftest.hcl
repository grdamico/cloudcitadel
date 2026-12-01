mock_provider "aws" {}

variables {
  name               = "cloudcitadel-test"
  vpc_cidr           = "10.50.0.0/22"
  availability_zones = ["eu-central-1a", "eu-central-1b"]
}

run "valid_inputs" {
  command = plan

  module {
    source = "../../modules/network"
  }

  assert {
    condition     = aws_vpc.this.cidr_block == "10.50.0.0/22" && toset([for subnet in aws_subnet.this : subnet.availability_zone]) == toset(["eu-central-1a", "eu-central-1b"])
    error_message = "The approved CIDR and zones must reach the network resources."
  }
}

run "alternative_valid_inputs" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    vpc_cidr           = "10.60.4.0/22"
    availability_zones = ["eu-central-1b", "eu-central-1c"]
  }

  assert {
    condition     = aws_vpc.this.cidr_block == "10.60.4.0/22" && aws_subnet.this["public-a"].cidr_block == "10.60.4.0/26"
    error_message = "The alternate CIDR must reach the VPC and its subnets."
  }

  assert {
    condition     = aws_subnet.this["public-a"].availability_zone == "eu-central-1b" && aws_subnet.this["public-b"].availability_zone == "eu-central-1c"
    error_message = "The alternate zones must reach the corresponding subnets."
  }
}

run "malformed_cidr" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    vpc_cidr = "invalid"
  }

  expect_failures = [var.vpc_cidr]
}

run "incorrect_prefix" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    vpc_cidr = "10.50.0.0/24"
  }

  expect_failures = [var.vpc_cidr]
}

run "noncanonical_cidr" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    vpc_cidr = "10.50.0.1/22"
  }

  expect_failures = [var.vpc_cidr]
}

run "ipv6_cidr" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    vpc_cidr = "2001:db8::/22"
  }

  expect_failures = [var.vpc_cidr]
}

run "one_zone" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    availability_zones = ["eu-central-1a"]
  }

  expect_failures = [var.availability_zones]
}

run "three_zones" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    availability_zones = ["eu-central-1a", "eu-central-1b", "eu-central-1c"]
  }

  expect_failures = [var.availability_zones]
}

run "duplicate_zones" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    availability_zones = ["eu-central-1a", "eu-central-1a"]
  }

  expect_failures = [var.availability_zones]
}

run "empty_zone" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    availability_zones = ["eu-central-1a", ""]
  }

  expect_failures = [var.availability_zones]
}

run "whitespace_zone" {
  command = plan

  module {
    source = "../../modules/network"
  }

  variables {
    availability_zones = ["eu-central-1a", "   "]
  }

  expect_failures = [var.availability_zones]
}
