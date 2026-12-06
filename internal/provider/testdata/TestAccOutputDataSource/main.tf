variable "name" {
  type = string
}

# Whether to read the outputs. The test uploads a state version once the workspace exists.
variable "read" {
  type = bool
}

resource "terrakube_organization" "test" {
  name           = var.name
  execution_mode = "local"
}

# The admin group can create organizations, but managing objects in one needs a team with the
# admin group's name and the matching manage_* permissions. Uploading a state version needs
# manage_state.
resource "terrakube_team" "admins" {
  organization_id  = terrakube_organization.test.id
  name             = "TERRAKUBE_ADMIN"
  manage_workspace = true
  manage_state     = true
}

resource "terrakube_workspace_cli" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = var.name
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

data "terrakube_output" "test" {
  count        = var.read ? 1 : 0
  organization = terrakube_organization.test.name
  workspace    = terrakube_workspace_cli.test.name
}
