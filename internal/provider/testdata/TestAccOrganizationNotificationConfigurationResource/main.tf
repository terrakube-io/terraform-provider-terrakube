variable "name" {
  type = string
}

variable "statuses" {
  type = list(string)
}

variable "message_style" {
  type = string
}

variable "active" {
  type = bool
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

# Terrakube only calls destination_url when a job reaches one of the statuses, so it doesn't need to
# exist.
resource "terrakube_organization_notification_configuration" "test" {
  depends_on       = [terrakube_team.admins]
  organization_id  = terrakube_organization.test.id
  name             = "deployments"
  description      = "Acceptance test notification"
  channel_type     = "WEBHOOK"
  destination_url  = "https://hooks.example.com/terrakube"
  trigger_statuses = var.statuses
  message_style    = var.message_style
  active           = var.active
}
