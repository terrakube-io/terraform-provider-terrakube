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
  manage_job       = true
}

resource "terrakube_organization_notification_configuration" "test" {
  depends_on       = [terrakube_team.admins]
  organization_id  = terrakube_organization.test.id
  name             = "deployments"
  description      = "Acceptance test notification"
  channel_type     = "SLACK"
  destination_url  = "https://hooks.slack.com/services/T0000/B0000/XXXX"
  trigger_statuses = ["completed", "rejected"]
  message_style    = "SIMPLE"
  active           = true
}

data "terrakube_notification_configuration" "test" {
  organization_id = terrakube_organization.test.id
  name            = terrakube_organization_notification_configuration.test.name
}
