resource "terrakube_default_project" "example" {
  organization_id = terrakube_organization.example.id
  project_id      = terrakube_project.example.id
}
