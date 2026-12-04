data "terrakube_workspace" "network" {
  name         = "network"
  organization = "my-organization"
}

data "terrakube_policy_set" "guardrails" {
  organization = "my-organization"
  name         = "blast-radius-guardrails"
}

# Look up the attachment of a policy set to a workspace.
data "terrakube_policy_attachment" "workspace" {
  policy_set_id = data.terrakube_policy_set.guardrails.id
  workspace_id  = data.terrakube_workspace.network.id
}

output "policy_attachment_id" {
  value = data.terrakube_policy_attachment.workspace.id
}
