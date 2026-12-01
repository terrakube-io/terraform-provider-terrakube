resource "terrakube_organization" "platform" {
  name           = "platform"
  description    = "Infrastructure managed by the platform team"
  execution_mode = "remote"
}

# Your token's groups can create organizations, but managing anything inside one needs a team
# with the group's name and the matching permissions in that organization.
resource "terrakube_team" "platform_admins" {
  organization_id   = terrakube_organization.platform.id
  name              = "TERRAKUBE_ADMIN"
  manage_workspace  = true
  manage_template   = true
  manage_vcs        = true
  manage_collection = true
  manage_state      = true
  manage_job        = true
}
