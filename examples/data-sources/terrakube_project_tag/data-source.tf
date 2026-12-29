data "terrakube_project_tag" "example" {
  organization_id = terrakube_organization.example.id
  project_id      = terrakube_project.example.id
  name            = "environment"
}
