variable "github_client_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_vcs" "github" {
  depends_on      = [terrakube_team.platform_admins]
  organization_id = terrakube_organization.platform.id
  name            = "github"
  description     = "GitHub OAuth app"
  vcs_type        = "GITHUB"
  endpoint        = "https://github.com"
  api_url         = "https://api.github.com"
  client_id       = "Iv1.0123456789abcdef"

  # Write-only: sent to Terrakube, never stored in the plan or the state.
  client_secret_wo         = var.github_client_secret
  client_secret_wo_version = 1
}
