data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_workspace" "network" {
  name         = "network"
  organization = data.terrakube_organization.org.name
}

# Gives the developers team its own permissions on the workspace.
resource "terrakube_workspace_access" "developers" {
  name            = "developers"
  organization_id = data.terrakube_organization.org.id
  workspace_id    = data.terrakube_workspace.network.id

  manage_job       = true # legacy field — plan_job/approve_job inherit from this when unset
  manage_state     = false
  manage_workspace = false
  plan_job         = true     # RBAC v2: required for "New Run" button
  approve_job      = false    # RBAC v2: required for apply approval
  destroy_job      = false    # Terrakube 2.34.0+: deny destroy runs for this custom role
  role             = "custom" # "custom" defers to boolean flags
}
