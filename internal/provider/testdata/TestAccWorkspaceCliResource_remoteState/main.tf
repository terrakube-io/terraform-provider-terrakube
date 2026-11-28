variable "name" {
  type = string
}

# When true, the state of terrakube_workspace_cli.shared is readable by the reader workspace
# only; when false, by every workspace in the organization.
variable "restricted" {
  type = bool
}

resource "terrakube_organization" "test" {
  name           = var.name
  execution_mode = "local"
}

# The admin group can create organizations, but managing workspaces in one needs a team with
# manage_workspace in that organization.
resource "terrakube_team" "admins" {
  organization_id  = terrakube_organization.test.id
  name             = "TERRAKUBE_ADMIN"
  manage_workspace = true
}

resource "terrakube_workspace_cli" "reader" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "${var.name}-reader"
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

resource "terrakube_workspace_cli" "shared" {
  depends_on          = [terrakube_team.admins]
  organization_id     = terrakube_organization.test.id
  name                = "${var.name}-shared"
  execution_mode      = "local"
  iac_type            = "tofu"
  iac_version         = "1.12.5"
  global_remote_state = !var.restricted
  shared_ids          = var.restricted ? [terrakube_workspace_cli.reader.id] : []
}

data "terrakube_workspace" "shared" {
  organization = terrakube_organization.test.name
  name         = terrakube_workspace_cli.shared.name
}
