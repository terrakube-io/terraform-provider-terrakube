data "terrakube_organization" "org" {
  name = "my-organization"
}

# Environment variable set in every run in the organization.
resource "terrakube_organization_variable" "region" {
  organization_id = data.terrakube_organization.org.id
  key             = "AWS_REGION"
  value           = "eu-west-1"
  description     = "Default AWS region"
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

# Terraform variable with an HCL value, parsed as a list.
resource "terrakube_organization_variable" "allowed_regions" {
  organization_id = data.terrakube_organization.org.id
  key             = "allowed_regions"
  value           = "[\"eu-west-1\", \"eu-central-1\"]"
  description     = "Regions workspaces may deploy to"
  category        = "TERRAFORM"
  sensitive       = false
  hcl             = true
}

# Write-only value (Terraform 1.11+ / OpenTofu 1.11+): sent to Terrakube but
# never stored in the plan or state. It must be sensitive. Bump
# value_wo_version to push a new value.
variable "datadog_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_organization_variable" "datadog_api_key" {
  organization_id  = data.terrakube_organization.org.id
  key              = "DD_API_KEY"
  value_wo         = var.datadog_api_key
  value_wo_version = 1
  description      = "Datadog API key"
  category         = "ENV"
  sensitive        = true
  hcl              = false
}
