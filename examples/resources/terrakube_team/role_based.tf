resource "terrakube_team" "admins" {
  name            = "terrakube-admins"
  organization_id = data.terrakube_organization.org.id
  role            = "admin" # all permissions granted by role
}
