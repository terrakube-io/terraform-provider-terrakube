data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_workspace" "network" {
  name         = "network"
  organization = data.terrakube_organization.org.name
}

data "terrakube_workspace_tag" "production" {
  name            = "production"
  workspace_id    = data.terrakube_workspace.network.id
  organization_id = data.terrakube_organization.org.id
}
