variable "name" {
  type = string
}

variable "description" {
  type = string
}

variable "client_id" {
  type = string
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
  manage_vcs       = true
  manage_workspace = true
}

# The connection is never authorized, so its status stays PENDING and nothing calls GitHub.
resource "terrakube_vcs" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "github"
  description     = var.description
  vcs_type        = "GITHUB"
  endpoint        = "https://github.com"
  api_url         = "https://api.github.com"
  client_id       = var.client_id
  client_secret   = "acceptance-client-secret"
}

data "terrakube_vcs" "test" {
  organization_id = terrakube_organization.test.id
  name            = terrakube_vcs.test.name
}
