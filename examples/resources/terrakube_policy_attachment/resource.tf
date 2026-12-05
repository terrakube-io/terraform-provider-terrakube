data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_policy_set" "blast_radius" {
  organization = data.terrakube_organization.org.name
  name         = "blast-radius-guardrails"
}

data "terrakube_workspace" "network" {
  name         = "network"
  organization = data.terrakube_organization.org.name
}

data "terrakube_project" "payments" {
  name         = "payments"
  organization = data.terrakube_organization.org.name
}

data "terrakube_organization_tag" "production" {
  organization_id = data.terrakube_organization.org.id
  name            = "production"
}

# Set exactly one of workspace_id, project_id and tag_id.

# One workspace.
resource "terrakube_policy_attachment" "network" {
  policy_set_id = data.terrakube_policy_set.blast_radius.id
  workspace_id  = data.terrakube_workspace.network.id
}

# Every workspace in the project.
resource "terrakube_policy_attachment" "payments" {
  policy_set_id = data.terrakube_policy_set.blast_radius.id
  project_id    = data.terrakube_project.payments.id
}

# Every workspace with the tag.
resource "terrakube_policy_attachment" "production" {
  policy_set_id = data.terrakube_policy_set.blast_radius.id
  tag_id        = data.terrakube_organization_tag.production.id
}
