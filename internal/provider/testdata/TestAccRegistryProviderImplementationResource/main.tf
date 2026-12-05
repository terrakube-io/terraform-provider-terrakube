variable "name" {
  type = string
}

variable "shasum" {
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
  organization_id = terrakube_organization.test.id
  provider_id     = terrakube_registry_provider.test.id
  version_number  = "1.2.3"
  protocols       = ["6.0"]
}

resource "terrakube_registry_provider_implementation" "test" {
  organization_id = terrakube_organization.test.id
  provider_id     = terrakube_registry_provider.test.id
  version_id      = terrakube_registry_provider_version.test.id
  os              = "linux"
  arch            = "amd64"
  filename        = "terraform-provider-internal_1.2.3_linux_amd64.zip"
  download_url    = "https://releases.example.com/internal/1.2.3/terraform-provider-internal_1.2.3_linux_amd64.zip"
  shasum          = var.shasum
}
