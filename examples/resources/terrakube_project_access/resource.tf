data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_project" "payments" {
  name         = "payments"
  organization = data.terrakube_organization.org.name
}

# Gives the developers team its own permissions on every workspace in the project.
resource "terrakube_project_access" "developers" {
  name            = "developers"
  organization_id = data.terrakube_organization.org.id
  project_id      = data.terrakube_project.payments.id

  manage_job       = true # legacy field — plan_job/approve_job inherit from this when unset
  manage_state     = false
  manage_workspace = false
  plan_job         = true     # RBAC v2: required for "New Run" button
  approve_job      = false    # RBAC v2: required for apply approval
  destroy_job      = false    # Terrakube 2.34.0+: deny destroy runs for this custom role
  role             = "custom" # "custom" defers to boolean flags
}
