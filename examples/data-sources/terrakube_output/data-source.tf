# Outputs of the latest run of the network workspace, for example to read the
# VPC ID in another configuration.
data "terrakube_output" "network" {
  workspace    = "network"
  organization = "my-organization"
}

output "vpc_id" {
  value = data.terrakube_output.network.nonsensitive_values.vpc_id
}
