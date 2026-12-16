data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_workspace" "manager" {
  name         = "terrakube-manager"
  organization = data.terrakube_organization.org.name
}

# Terrakube issues the workspace's token for this audience.
resource "terrakube_workspace_variable" "terrakube_audience" {
  organization_id = data.terrakube_organization.org.id
  workspace_id    = data.terrakube_workspace.manager.id
  key             = "TERRAKUBE_WORKLOAD_IDENTITY_AUDIENCE_TERRAKUBE"
  value           = "terrakube-manager"
  description     = "Audience of the workload identity token the terrakube provider sends"
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

# Trust tokens from Terrakube's workload identity issuer for that audience...
resource "terrakube_federated_credential" "manager" {
  name = "terrakube-manager"
  # The API's URL, unless the server overrides the dynamic credentials hostname.
  issuer_url = "https://terrakube-api.example.com"
  audience   = terrakube_workspace_variable.terrakube_audience.value
}

# ...but only this workspace's.
resource "terrakube_federated_credential_claim" "manager_workspace" {
  federated_credential_id = terrakube_federated_credential.manager.id
  claim_key               = "sub"
  claim_value             = "organization:my-organization:workspace:terrakube-manager"
}

# A token the credential accepts acts as the team with the same name.
resource "terrakube_team" "manager" {
  name            = terrakube_federated_credential.manager.name
  organization_id = data.terrakube_organization.org.id
  role            = "write" # can manage workspaces
}
