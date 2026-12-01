variable "name" {
  type = string
}

variable "manage_state" {
  type = bool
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

# Another team, as it would map to a group of developers in the identity provider.
resource "terrakube_team" "test" {
  organization_id  = terrakube_organization.test.id
  name             = "developers"
  manage_workspace = true
  manage_state     = var.manage_state
  manage_job       = false
}
