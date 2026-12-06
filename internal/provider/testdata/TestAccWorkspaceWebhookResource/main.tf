variable "name" {
  type = string
}

variable "branch" {
  type = string
}

variable "priority" {
  type = number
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
  manage_vcs       = true
  manage_template  = true
}

# A GitHub connection on hosts that don't resolve. It is never authorized, and Terrakube reaches
# GitHub only from a background job, which fails without leaving the machine.
resource "terrakube_vcs" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "github"
  description     = "Acceptance test connection"
  vcs_type        = "GITHUB"
  client_id       = "client-id"
  client_secret   = "client-secret"
  endpoint        = "https://github.invalid"
  api_url         = "https://api.github.invalid"
}

data "terrakube_organization_template" "plan" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "Plan"
}

resource "terrakube_workspace_vcs" "test" {
  organization_id = terrakube_organization.test.id
  name            = var.name
  repository      = "https://github.invalid/example/infrastructure.git"
  vcs_id          = terrakube_vcs.test.id
  template_id     = data.terrakube_organization_template.plan.id
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

# With migrated_v2, Terrakube shares one webhook per repository and sets it up in a background
# job. Without it, creating the webhook calls the GitHub API straight away.
resource "terrakube_workspace_webhook_v2" "test" {
  organization_id = terrakube_organization.test.id
  workspace_id    = terrakube_workspace_vcs.test.id
  migrated_v2     = true
}

resource "terrakube_workspace_webhook_event" "test" {
  webhook_id  = terrakube_workspace_webhook_v2.test.id
  event       = "PUSH"
  branch      = [var.branch]
  path        = ["terraform/*"]
  path_type   = "PATTERN"
  priority    = var.priority
  template_id = data.terrakube_organization_template.plan.id
}
