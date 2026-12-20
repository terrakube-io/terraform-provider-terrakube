# Authenticate with an OIDC token that a Terrakube federated credential trusts,
# instead of an API token. The CI job puts the token in this variable.
provider "terrakube" {
  endpoint                                 = "https://terrakube-api.example.com"
  identity_token_environment_variable_name = "TERRAKUBE_OIDC_TOKEN"
}
