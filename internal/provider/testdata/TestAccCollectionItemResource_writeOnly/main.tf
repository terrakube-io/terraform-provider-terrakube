variable "name" {
  type = string
}

variable "value" {
  type      = string
  sensitive = true
}

variable "value_version" {
  type = number
}

resource "terrakube_organization" "test" {
  name           = var.name
  execution_mode = "local"
}

# The admin group can create organizations, but managing collections in one needs a team with the
# admin group's name and manage_collection.
resource "terrakube_team" "admins" {
  organization_id   = terrakube_organization.test.id
  name              = "TERRAKUBE_ADMIN"
  manage_collection = true
  manage_workspace  = true
}

resource "terrakube_collection" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "shared-settings"
  description     = "Acceptance test collection"
  priority        = 10
}

# value_wo is never stored in state. Terrakube only gets a new value when value_wo_version changes.
resource "terrakube_collection_item" "test" {
  organization_id  = terrakube_organization.test.id
  collection_id    = terrakube_collection.test.id
  key              = "ACC_WRITE_ONLY"
  value_wo         = var.value
  value_wo_version = var.value_version
  description      = "Acceptance test write-only item"
  category         = "ENV"
  sensitive        = true
  hcl              = false
}
