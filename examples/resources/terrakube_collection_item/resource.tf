data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_collection" "aws_defaults" {
  organization_id = data.terrakube_organization.org.id
  name            = "aws-defaults"
}

# Environment variable set in every run.
resource "terrakube_collection_item" "region" {
  organization_id = data.terrakube_organization.org.id
  collection_id   = data.terrakube_collection.aws_defaults.id
  key             = "AWS_REGION"
  value           = "eu-west-1"
  description     = "Default AWS region"
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

# Terraform variable with an HCL value, parsed as a map.
resource "terrakube_collection_item" "default_tags" {
  organization_id = data.terrakube_organization.org.id
  collection_id   = data.terrakube_collection.aws_defaults.id
  key             = "default_tags"
  value           = "{ owner = \"platform-team\", managed_by = \"terrakube\" }"
  description     = "Tags added to every AWS resource"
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

resource "terrakube_collection_item" "datadog_api_key" {
  organization_id  = data.terrakube_organization.org.id
  collection_id    = data.terrakube_collection.aws_defaults.id
  key              = "DD_API_KEY"
  value_wo         = var.datadog_api_key
  value_wo_version = 1
  description      = "Datadog API key"
  category         = "ENV"
  sensitive        = true
  hcl              = false
}
