data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_vcs" "github" {
  organization_id = data.terrakube_organization.org.id
  name            = "github"
}

resource "terrakube_policy_set" "blast_radius" {
  organization_id   = data.terrakube_organization.org.id
  name              = "blast-radius-guardrails"
  description       = "Limits accidental destruction and excessive resource blast radius"
  enforcement_level = "soft_mandatory"
  override_team     = "secops-approvers"

  # Evaluate every workspace in the organization, without attachments.
  global = true

  # The Rego policies are read from this repository through the VCS connection.
  vcs_id     = data.terrakube_vcs.github.id
  repository = "https://github.com/my-organization/terrakube-policies.git"
  branch     = "main"
  folder     = "bundles/common/blast_radius"
}
