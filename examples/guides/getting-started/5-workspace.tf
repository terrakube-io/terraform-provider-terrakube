resource "terrakube_workspace_vcs" "network_prod" {
  organization_id = terrakube_organization.platform.id
  project_id      = terrakube_project.network.id
  name            = "network-prod"
  description     = "Production network"
  repository      = "https://github.com/example-org/network.git"
  branch          = "main"
  folder          = "/environments/prod"
  vcs_id          = terrakube_vcs.github.id
  template_id     = data.terrakube_organization_template.plan_and_apply.id
  execution_mode  = "remote"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}
