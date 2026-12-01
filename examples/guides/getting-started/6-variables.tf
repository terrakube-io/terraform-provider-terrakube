# A Terraform variable: the configuration in the repository reads it as var.region.
resource "terrakube_workspace_variable" "region" {
  organization_id = terrakube_organization.platform.id
  workspace_id    = terrakube_workspace_vcs.network_prod.id
  key             = "region"
  value           = "eu-west-1"
  description     = "Region to deploy to"
  category        = "TERRAFORM"
  sensitive       = false
  hcl             = false
}

# An environment variable for the run. Secrets go in value_wo, which must be sensitive.
variable "cloud_api_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_workspace_variable" "cloud_api_token" {
  organization_id  = terrakube_organization.platform.id
  workspace_id     = terrakube_workspace_vcs.network_prod.id
  key              = "CLOUD_API_TOKEN"
  value_wo         = var.cloud_api_token
  value_wo_version = 1
  description      = "Token for the cloud provider"
  category         = "ENV"
  sensitive        = true
  hcl              = false
}
