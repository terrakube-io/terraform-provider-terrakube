data "terrakube_organization" "org" {
  name = "my-organization"
}

# Trust GitHub Actions tokens issued for this audience...
resource "terrakube_federated_credential" "github" {
  name       = "github-terrakube-config"
  issuer_url = "https://token.actions.githubusercontent.com"
  audience   = "terrakube"
}

# ...but only from the main branch of one repository. A token from a pull request
# or another branch has a different subject, so it is not accepted.
resource "terrakube_federated_credential_claim" "main_branch" {
  federated_credential_id = terrakube_federated_credential.github.id
  claim_key               = "sub"
  claim_value             = "repo:my-org/terrakube-config:ref:refs/heads/main"
}

# A token the credential accepts acts as the team with the same name.
resource "terrakube_team" "github" {
  name            = terrakube_federated_credential.github.name
  organization_id = data.terrakube_organization.org.id
  role            = "write" # can manage workspaces
}
