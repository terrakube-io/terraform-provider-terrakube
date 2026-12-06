variable "name" {
  type = string
}

resource "terrakube_organization" "test" {
  name           = var.name
  execution_mode = "local"
}

# The admin group can create organizations, but managing objects in one needs a team with the
# admin group's name. Policies need the admin role: terrakube_team has no manage_policies.
resource "terrakube_team" "admins" {
  organization_id = terrakube_organization.test.id
  name            = "TERRAKUBE_ADMIN"
  role            = "admin"
}

# workspace or tag: what the policy set is attached to.
variable "target" {
  type = string
}

resource "terrakube_policy_set" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "guardrails"
}

resource "terrakube_workspace_cli" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "network"
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

resource "terrakube_organization_tag" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "production"
}

resource "terrakube_policy_attachment" "test" {
  policy_set_id = terrakube_policy_set.test.id
  workspace_id  = var.target == "workspace" ? terrakube_workspace_cli.test.id : null
  tag_id        = var.target == "tag" ? terrakube_organization_tag.test.id : null
}

data "terrakube_policy_attachment" "test" {
  count         = var.target == "workspace" ? 1 : 0
  policy_set_id = terrakube_policy_set.test.id
  workspace_id  = terrakube_policy_attachment.test.workspace_id
}
