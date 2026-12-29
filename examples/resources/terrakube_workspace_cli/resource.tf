data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_project" "project" {
  organization = data.terrakube_organization.org.name
  name         = "payments"
}

data "terrakube_ssh" "module_key" {
  organization_id = data.terrakube_organization.org.id
  name            = "module-key"
}

data "terrakube_self_hosted_agent" "agent" {
  organization_id = data.terrakube_organization.org.id
  name            = "private-network"
}

resource "terrakube_workspace_cli" "network" {
  organization_id = data.terrakube_organization.org.id
  name            = "network"
  description     = "VPC and subnets, run by the CLI with a cloud block"
  execution_mode  = "remote"
  iac_type        = "terraform"
  iac_version     = "1.5.7"
}

resource "terrakube_workspace_cli" "local_dev" {
  organization_id = data.terrakube_organization.org.id
  name            = "local-dev"
  description     = "Runs on the developer's machine; Terrakube only stores the state"
  execution_mode  = "local"
  iac_type        = "tofu"
  iac_version     = "1.7.0"
}

resource "terrakube_workspace_cli" "payments_api" {
  organization_id = data.terrakube_organization.org.id
  name            = "payments-api"
  description     = "Payments API, in the payments project"
  execution_mode  = "remote"
  iac_type        = "terraform"
  iac_version     = "1.5.7"
  project_id      = data.terrakube_project.project.id

  # Optional: folder (working directory) in which the workspace runs.
  folder = "/services/payments-api"

  # Terrakube 2.34.0+: require approval permission for applies without an approval step.
  require_approve_to_apply = true

  # Optional: use an org SSH key to download private Terraform/OpenTofu
  # modules referenced via git-based module sources in this workspace.
  module_ssh_key = data.terrakube_ssh.module_key.id

  # Optional: pin this workspace's remote runs to a specific self-hosted
  # executor agent instead of the organization's default executor.
  agent_id                = data.terrakube_self_hosted_agent.agent.id
  inherit_execution_mode  = true
  inherit_agent           = false
  project_remote_state    = false
  drift_detection_enabled = true
  drift_schedule_mode     = "NIGHTLY_BATCH"
}
