# Creating a VCS workspace doesn't register a webhook in the repository. Add one to start runs
# on pushes and pull requests.
resource "terrakube_workspace_webhook_v2" "network_prod" {
  organization_id = terrakube_organization.platform.id
  workspace_id    = terrakube_workspace_vcs.network_prod.id
}

resource "terrakube_workspace_webhook_event" "push_main" {
  webhook_id  = terrakube_workspace_webhook_v2.network_prod.id
  event       = "PUSH"
  branch      = ["main"]
  path        = ["^environments/prod/.*\\.tf$"]
  priority    = 100
  template_id = data.terrakube_organization_template.plan_and_apply.id
}
