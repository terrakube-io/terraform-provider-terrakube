resource "terrakube_workspace_access" "writers" {
  name            = "platform-team"
  organization_id = data.terrakube_organization.org.id
  workspace_id    = data.terrakube_workspace.network.id
  role            = "write" # plan+apply+workspace+state permissions granted by role
}
