data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_self_hosted_agent" "private_network" {
  organization_id = data.terrakube_organization.org.id
  name            = "private-network"
}
