data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_ssh" "github_key" {
  name            = "github-key"
  organization_id = data.terrakube_organization.org.id
}
