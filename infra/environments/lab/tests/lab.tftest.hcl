mock_provider "aws" {}

run "lab_wiring" {
  command = plan

  assert {
    condition     = toset(keys(output.subnet_ids)) == toset(["public-a", "public-b", "private-app-a", "private-app-b", "isolated-db-a", "isolated-db-b"])
    error_message = "The lab must expose all six approved subnet keys."
  }

  assert {
    condition     = toset(keys(output.route_table_ids)) == toset(["public", "private-app", "isolated-db"])
    error_message = "The lab must expose the three dedicated route table keys."
  }

  assert {
    condition     = toset(keys(output.security_group_ids)) == toset(["sg-alb", "sg-app", "sg-db"])
    error_message = "The lab must expose the three dedicated security group keys."
  }
}
