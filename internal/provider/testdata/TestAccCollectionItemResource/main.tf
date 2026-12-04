variable "name" {
  type = string
}

variable "value" {
  type = string
}

variable "description" {
  type = string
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

resource "terrakube_collection_item" "test" {
  organization_id = terrakube_organization.test.id
  collection_id   = terrakube_collection.test.id
  key             = "ACC_ITEM"
  value           = var.value
  description     = var.description
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

# Terrakube never returns the value of a sensitive item, so the provider keeps the configured one.
resource "terrakube_collection_item" "secret" {
  organization_id = terrakube_organization.test.id
  collection_id   = terrakube_collection.test.id
  key             = "ACC_SECRET"
  value           = var.value
  description     = var.description
  category        = "ENV"
  sensitive       = true
  hcl             = false
}
