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

variable "value" {
  type = string
}

resource "terrakube_policy_set" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "guardrails"
}

resource "terrakube_policy_set_parameter" "test" {
  policy_set_id = terrakube_policy_set.test.id
  key           = "max_resource_changes"
  value         = var.value
  description   = "Maximum number of resources a plan may change"
}

data "terrakube_policy_set_parameter" "test" {
  policy_set_id = terrakube_policy_set.test.id
  key           = terrakube_policy_set_parameter.test.key
}
