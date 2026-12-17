resource "terrakube_organization" "platform" {
  name        = "platform"
  description = "Platform infrastructure"
}

resource "terrakube_project" "platform" {
  organization_id = terrakube_organization.platform.id
  name            = "platform"
  description     = "Platform workspaces"
}

variable "default_agent_pool_id" {
  type        = string
  description = "ID of an agent pool available to the organization."
}

resource "terrakube_organization_settings" "platform" {
  organization_id = terrakube_organization.platform.id
  # Setting a default project asynchronously assigns unassigned workspaces.
  # Terrakube builds without the fix for issue #4207 may also move assigned workspaces.
  default_project_id       = terrakube_project.platform.id
  project_landing_tab      = "overview"
  pr_comment_apply_minimum = "approved_pull_request"
  default_execution_mode   = "remote"
  default_agent_pool_id    = var.default_agent_pool_id

  managed_in_code = {
    repository_url = "https://github.com/example/terrakube-config"
    settings_mode  = "notice"
  }
}
