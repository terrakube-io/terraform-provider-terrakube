data "terrakube_organization" "org" {
  name = "my-organization"
}

resource "terrakube_project" "payments" {
  name            = "payments"
  organization_id = data.terrakube_organization.org.id
  description     = "Workspaces of the payments service"
}
