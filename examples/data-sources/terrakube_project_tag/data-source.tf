data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_project" "example" {
  organization = data.terrakube_organization.org.name
  name         = "payments"
}

data "terrakube_project_tag" "example" {
  organization_id = data.terrakube_organization.org.id
  project_id      = data.terrakube_project.example.id
  name            = "environment"
}
