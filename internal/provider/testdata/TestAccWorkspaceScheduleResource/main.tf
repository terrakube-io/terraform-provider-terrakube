variable "name" {
  type = string
}

variable "schedule" {
  type = string
}

variable "template" {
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

# Every new organization gets the default templates "Plan" and "Plan and apply".
data "terrakube_organization_template" "test" {
  organization_id = terrakube_organization.test.id
  name            = var.template
}

# Quartz cron for 02:00 on 1 January, so the schedule never runs a job during the test.
resource "terrakube_workspace_schedule" "test" {
  workspace_id = terrakube_workspace_cli.test.id
  template_id  = data.terrakube_organization_template.test.id
  schedule     = var.schedule
}
