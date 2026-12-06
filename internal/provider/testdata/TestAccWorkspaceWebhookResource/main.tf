variable "name" {
  type = string
}

variable "branch" {
  type = string
}

variable "priority" {
  type = number
}

# The last two steps remove the event, then the webhook, before the destroy removes the VCS
# connection. See TestAccWorkspaceWebhookResource.
variable "event" {
  type    = bool
  default = true
}

variable "webhook" {
  type    = bool
  default = true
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

# A GitHub connection on a port where nothing listens. It is never authorized, and Terrakube reaches
# GitHub only from a background job, which fails at once without leaving the API container.
resource "terrakube_vcs" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "github"
  description     = "Acceptance test connection"
  vcs_type        = "GITHUB"
  client_id       = "client-id"
  client_secret   = "client-secret"
  endpoint        = "http://127.0.0.1:1"
  api_url         = "http://127.0.0.1:1"
}

data "terrakube_organization_template" "plan" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "Plan"
}

resource "terrakube_workspace_vcs" "test" {
  organization_id = terrakube_organization.test.id
  name            = var.name
  # Terrakube keeps one repository webhook per repository URL across organizations, so each run
  # uses its own.
  repository     = "https://github.invalid/example/${var.name}.git"
  vcs_id         = terrakube_vcs.test.id
  template_id    = data.terrakube_organization_template.plan.id
  execution_mode = "local"
  iac_type       = "tofu"
  iac_version    = "1.12.5"
}

# With migrated_v2, Terrakube shares one webhook per repository and sets it up in a background
# job. Without it, creating the webhook calls the GitHub API straight away.
resource "terrakube_workspace_webhook_v2" "test" {
  count           = var.webhook ? 1 : 0
  organization_id = terrakube_organization.test.id
  workspace_id    = terrakube_workspace_vcs.test.id
  migrated_v2     = true
}

resource "terrakube_workspace_webhook_event" "test" {
  count       = var.webhook && var.event ? 1 : 0
  webhook_id  = terrakube_workspace_webhook_v2.test[0].id
  event       = "PUSH"
  branch      = [var.branch]
  path        = ["terraform/*"]
  path_type   = "PATTERN"
  priority    = var.priority
  template_id = data.terrakube_organization_template.plan.id
}
