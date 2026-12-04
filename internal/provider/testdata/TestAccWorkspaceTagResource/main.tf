variable "name" {
  type = string
}

variable "value" {
  type    = string
  default = null
}

resource "terrakube_organization" "test" {
  name           = var.name
  execution_mode = "local"
}

# The admin group can create organizations, but managing objects in one needs a team with the
# admin group's name and the matching manage_* permissions.
resource "terrakube_team" "admins" {
  organization_id  = terrakube_organization.test.id
  name             = "TERRAKUBE_ADMIN"
  manage_workspace = true
  manage_template  = true
}

resource "terrakube_workspace_cli" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = var.name
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

resource "terrakube_organization_tag" "environment" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "environment"
}

resource "terrakube_workspace_tag" "test" {
  organization_id = terrakube_organization.test.id
  workspace_id    = terrakube_workspace_cli.test.id
  tag_id          = terrakube_organization_tag.environment.id
  value           = var.value
}
