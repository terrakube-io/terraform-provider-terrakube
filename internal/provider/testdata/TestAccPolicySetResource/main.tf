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

variable "description" {
  type = string
}

variable "enforcement_level" {
  type = string
}

resource "terrakube_policy_set" "test" {
  depends_on        = [terrakube_team.admins]
  organization_id   = terrakube_organization.test.id
  name              = "guardrails"
  description       = var.description
  enforcement_level = var.enforcement_level
  override_team     = "TERRAKUBE_ADMIN"
}

data "terrakube_policy_set" "test" {
  organization = terrakube_organization.test.name
  name         = terrakube_policy_set.test.name
}
