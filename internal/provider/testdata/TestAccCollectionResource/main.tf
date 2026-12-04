variable "name" {
  type = string
}

variable "collection_name" {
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
  name            = var.collection_name
  description     = var.description
  priority        = 10
}
