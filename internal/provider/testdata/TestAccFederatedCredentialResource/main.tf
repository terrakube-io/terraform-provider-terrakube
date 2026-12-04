variable "name" {
  type = string
}

variable "audience" {
  type = string
}

# Federated credentials are global, not part of an organization, so the name is random.
resource "terrakube_federated_credential" "test" {
  name       = var.name
  issuer_url = "https://token.actions.githubusercontent.com"
  audience   = var.audience
}
