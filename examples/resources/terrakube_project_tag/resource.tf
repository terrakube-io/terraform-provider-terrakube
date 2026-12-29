resource "terrakube_project_tag" "example" {
  organization_id = terrakube_organization.example.id
  project_id      = terrakube_project.example.id
  tag_id          = terrakube_organization_tag.environment.id
  value           = "dev"
}
