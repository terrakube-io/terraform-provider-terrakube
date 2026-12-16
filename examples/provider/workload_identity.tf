# In a Terrakube run, authenticate with the run's own workload identity token
# instead of an API token. Terrakube puts the token in this variable when the
# workspace sets TERRAKUBE_WORKLOAD_IDENTITY_AUDIENCE_TERRAKUBE.
provider "terrakube" {
  endpoint                                 = "https://terrakube-api.example.com"
  identity_token_environment_variable_name = "TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE"
}
