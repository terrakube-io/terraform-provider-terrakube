variable "name" {
  type = string
}

variable "description" {
  type = string
}

variable "step_name" {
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
  manage_template  = true
}

resource "terrakube_organization_template" "test" {
  depends_on      = [terrakube_team.admins]
  organization_id = terrakube_organization.test.id
  name            = "acceptance"
  description     = var.description
  version         = "1.0.0"
  content         = <<-EOT
    flow:
      - type: "terraformPlan"
        name: "${var.step_name}"
        step: 100
  EOT
}
