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
  manage_provider  = true
  manage_workspace = true
  manage_job       = true
}

resource "terrakube_workspace_cli" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = var.name
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}

data "terrakube_organization_template" "plan" {
  organization_id = terrakube_organization.test.id
  name            = "Plan"
}

# Quartz cron for 02:00 on 1 January, so the schedule never runs a job during the test.
resource "terrakube_workspace_schedule" "test" {
  workspace_id = terrakube_workspace_cli.test.id
  template_id  = data.terrakube_organization_template.plan.id
  schedule     = "0 0 2 1 1 ?"
}

data "terrakube_workspace_schedule" "test" {
  workspace_id = terrakube_workspace_cli.test.id
  template_id  = terrakube_workspace_schedule.test.template_id
}
