provider "aws" {
  region = "eu-central-1"
}

module "network" {
  source = "../../modules/network"

  name               = "cloudcitadel-lab"
  vpc_cidr           = "10.50.0.0/22"
  availability_zones = ["eu-central-1a", "eu-central-1b"]

  tags = {
    Project     = "CloudCitadel"
    Environment = "lab"
    ManagedBy   = "Terraform"
  }
}
