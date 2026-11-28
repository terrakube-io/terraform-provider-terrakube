variable "name" {
  type = string
}

variable "module_name" {
  type = string
}

variable "description" {
  type = string
}

resource "terrakube_organization" "test" {
  name           = var.name
  execution_mode = "local"
}

# The admin group can create organizations, but managing modules in one needs a team with
# manage_module in that organization.
resource "terrakube_team" "admins" {
  organization_id = terrakube_organization.test.id
  name            = "TERRAKUBE_ADMIN"
  manage_module   = true
}

resource "terrakube_module" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = var.module_name
  description     = var.description
  provider_name   = "aws"
  # A repository that does not resolve. Creating a module starts a refresh that lists the
  # repository's tags and then saves the whole module, which can undo an update made while it ran
  # (Terrakube 2.34). With no tags the refresh stops before saving, so the steps that update the
  # module are not raced.
  source = "https://example.invalid/terrakube/module.git"
}
