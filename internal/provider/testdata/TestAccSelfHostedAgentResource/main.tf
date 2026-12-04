variable "name" {
  type = string
}

variable "description" {
  type = string
}

variable "url" {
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

# Terrakube doesn't contact the agent until a job runs on it, so the URL doesn't need to exist.
resource "terrakube_self_hosted_agent" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "build-agent"
  description     = var.description
  url             = var.url
}

data "terrakube_self_hosted_agent" "test" {
  organization_id = terrakube_organization.test.id
  name            = terrakube_self_hosted_agent.test.name
}
