variable "name" {
  type = string
}

# Which of the two organizations the tag belongs to: "a" or "b".
variable "owner" {
  type = string
}

resource "terrakube_organization" "a" {
  name           = "${var.name}-a"
  execution_mode = "local"
}

resource "terrakube_organization" "b" {
  name           = "${var.name}-b"
  execution_mode = "local"
}

resource "terrakube_organization_tag" "test" {
  organization_id = var.owner == "a" ? terrakube_organization.a.id : terrakube_organization.b.id
  name            = var.name
}
