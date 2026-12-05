data "terrakube_organization" "org" {
  name = "my-organization"
}

# The client ID and secret of a GitHub OAuth app. The secret is stored in the
# Terraform state. After apply, open connect_url to authorize the connection.
variable "github_oauth_client_secret" {
  type      = string
  sensitive = true
}

resource "terrakube_vcs" "github" {
  organization_id = data.terrakube_organization.org.id
  name            = "github"
  description     = "GitHub OAuth app for workspaces and modules"
  vcs_type        = "GITHUB"
  client_id       = "Iv1.1b9b7b1b1b1b1b1b"
  client_secret   = var.github_oauth_client_secret
  endpoint        = "https://github.com"
  api_url         = "https://api.github.com"
}

# Write-only secret (Terraform 1.11+ / OpenTofu 1.11+): sent to Terrakube but
# never stored in the plan or state. Bump client_secret_wo_version to push a
# new secret. private_key_wo / private_key_wo_version work the same way.
variable "github_oauth_client_secret_wo" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_vcs" "github_wo" {
  organization_id          = data.terrakube_organization.org.id
  name                     = "github-write-only"
  description              = "github connection with a write-only secret"
  vcs_type                 = "GITHUB"
  client_id                = "Iv1.1b9b7b1b1b1b1b1b"
  client_secret_wo         = var.github_oauth_client_secret_wo
  client_secret_wo_version = 1
  endpoint                 = "https://github.com"
  api_url                  = "https://api.github.com"
}
