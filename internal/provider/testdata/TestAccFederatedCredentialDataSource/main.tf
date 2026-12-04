variable "name" {
  type = string
}

resource "terrakube_federated_credential" "test" {
  name       = var.name
  issuer_url = "https://token.actions.githubusercontent.com"
  audience   = "terrakube"
}

data "terrakube_federated_credential" "test" {
  name = terrakube_federated_credential.test.name
}
