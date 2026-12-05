variable "name" {
  type = string
}

variable "protocols" {
  type = list(string)
}

variable "status" {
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

resource "terrakube_registry_provider" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "internal"
  description     = "Acceptance test provider"
}

resource "terrakube_registry_provider_version" "test" {
  organization_id     = terrakube_organization.test.id
  provider_id         = terrakube_registry_provider.test.id
  version_number      = "1.2.3"
  protocols           = var.protocols
  status              = var.status
  deprecation_message = var.status == "active" ? null : "Upgrade to 2.0.0"
}
