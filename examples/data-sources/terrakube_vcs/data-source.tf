data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_vcs" "github" {
  name            = "github"
  organization_id = data.terrakube_organization.org.id
}

# PENDING until someone opens the connection's connect URL and authorizes it.
output "github_status" {
  value = data.terrakube_vcs.github.status
}
