resource "terrakube_project_access" "admins" {
  name            = "platform-team"
  organization_id = data.terrakube_organization.org.id
  project_id      = data.terrakube_project.payments.id
  role            = "admin" # all permissions granted by role
}
