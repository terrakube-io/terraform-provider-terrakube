variable "name" {
  type = string
}

# Whether to read the outputs. Terraform opens an ephemeral resource while it plans, so the
# workspace has to exist first.
variable "read" {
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

resource "terrakube_workspace_cli" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = var.name
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

# A new workspace has no runs, so it has no outputs yet.
ephemeral "terrakube_output" "test" {
  count        = var.read ? 1 : 0
  organization = terrakube_organization.test.name
  workspace    = terrakube_workspace_cli.test.name
}

provider "echo" {
  data = one(ephemeral.terrakube_output.test[*].nonsensitive_values)
}

# Created only when the outputs are read, so it echoes what the ephemeral resource returned.
resource "echo" "outputs" {
  count = var.read ? 1 : 0
}
