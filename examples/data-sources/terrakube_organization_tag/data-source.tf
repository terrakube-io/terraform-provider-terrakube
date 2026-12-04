data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_organization_tag" "production" {
  organization_id = data.terrakube_organization.org.id
  name            = "production"
}
