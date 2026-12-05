data "terrakube_organization" "org" {
  name = "my-organization"
}

# Tags group workspaces. A policy set can be attached to every workspace with a tag.
resource "terrakube_organization_tag" "production" {
  name            = "production"
  organization_id = data.terrakube_organization.org.id
}
