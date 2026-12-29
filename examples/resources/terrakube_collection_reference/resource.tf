
data "terrakube_project" "example" {
  organization = data.terrakube_organization.org.name
  name         = "payments"
}

data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_collection" "aws_defaults" {
  organization_id = data.terrakube_organization.org.id
  name            = "aws-defaults"
}

data "terrakube_workspace" "network" {
  name         = "network"
  organization = data.terrakube_organization.org.name
}

# Runs in the network workspace get the collection's variables.
resource "terrakube_collection_reference" "network" {
  organization_id = data.terrakube_organization.org.id
  collection_id   = data.terrakube_collection.aws_defaults.id
  workspace_id    = data.terrakube_workspace.network.id
  description     = "AWS defaults for the network workspace"
}

# Terrakube 2.35 or later
resource "terrakube_collection_reference" "project" {
  organization_id = data.terrakube_organization.org.id
  collection_id   = data.terrakube_collection.aws_defaults.id
  scope           = "PROJECT"
  project_id      = data.terrakube_project.example.id
}
