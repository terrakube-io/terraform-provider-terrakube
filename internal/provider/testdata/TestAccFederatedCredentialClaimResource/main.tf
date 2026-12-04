variable "name" {
  type = string
}

variable "claim_value" {
  type = string
}

resource "terrakube_federated_credential" "test" {
  name       = var.name
  issuer_url = "https://token.actions.githubusercontent.com"
  audience   = "terrakube"
}

resource "terrakube_federated_credential_claim" "test" {
  federated_credential_id = terrakube_federated_credential.test.id
  claim_key               = "repository_owner"
  claim_value             = var.claim_value
}
