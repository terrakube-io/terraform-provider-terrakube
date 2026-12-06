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

variable "justification" {
  type = string
}

variable "expires_at" {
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

resource "terrakube_policy_exemption" "test" {
  organization_id  = terrakube_organization.test.id
  policy_set_id    = terrakube_policy_set.test.id
  rule_id          = "no_public_buckets"
  ticket_reference = "SEC-1"
  justification    = var.justification
  expires_at       = var.expires_at
  workspace_id     = terrakube_workspace_cli.test.id
}

data "terrakube_policy_exemption" "test" {
  organization = terrakube_organization.test.name
  rule_id      = terrakube_policy_exemption.test.rule_id
}
