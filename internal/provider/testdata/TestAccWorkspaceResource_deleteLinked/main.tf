variable "name" {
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
  manage_workspace = true
  manage_vcs       = true
}

data "terrakube_organization_template" "plan" {
  organization_id = terrakube_organization.test.id
  name            = "Plan"
}

resource "terrakube_project" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "linked"
}

# The connection is never authorized, which is enough to link it to a workspace.
resource "terrakube_vcs" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "linked"
  description     = "Acceptance test VCS connection"
  vcs_type        = "GITHUB"
  endpoint        = "https://github.com"
  api_url         = "https://api.github.com"
  client_id       = "acceptance-client-id"
  client_secret   = "acceptance-client-secret"
}

resource "terrakube_self_hosted_agent" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "linked"
  description     = "Acceptance test agent"
  url             = "http://agent.example.com"
}

resource "terrakube_workspace_vcs" "test" {
  organization_id = terrakube_organization.test.id
  project_id      = terrakube_project.test.id
  vcs_id          = terrakube_vcs.test.id
  agent_id        = terrakube_self_hosted_agent.test.id
  name            = "${var.name}-vcs"
  repository      = "https://github.com/example/infrastructure.git"
  branch          = "main"
  template_id     = data.terrakube_organization_template.plan.id
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

resource "terrakube_workspace_cli" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  project_id      = terrakube_project.test.id
  agent_id        = terrakube_self_hosted_agent.test.id
  name            = "${var.name}-cli"
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}
