data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_workspace" "web" {
  name         = "web"
  organization = data.terrakube_organization.org.name
}

# Terraform variable, as if passed with -var.
resource "terrakube_workspace_variable" "instance_type" {
  organization_id = data.terrakube_organization.org.id
  workspace_id    = data.terrakube_workspace.web.id
  key             = "instance_type"
  value           = "t3.small"
  description     = "EC2 instance type for the web servers"
  category        = "TERRAFORM"
  sensitive       = false
  hcl             = false
}

# Environment variable set in every run of the workspace.
resource "terrakube_workspace_variable" "log_level" {
  organization_id = data.terrakube_organization.org.id
  workspace_id    = data.terrakube_workspace.web.id
  key             = "TF_LOG"
  value           = "INFO"
  description     = "Terraform log level"
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

# Write-only value (Terraform 1.11+ / OpenTofu 1.11+): sent to Terrakube but
# never stored in the plan or state. It must be sensitive. Bump
# value_wo_version to push a new value.
variable "db_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_workspace_variable" "db_password" {
  organization_id  = data.terrakube_organization.org.id
  workspace_id     = data.terrakube_workspace.web.id
  key              = "db_password"
  value_wo         = var.db_password
  value_wo_version = 1
  description      = "Database password"
  category         = "TERRAFORM"
  sensitive        = true
  hcl              = false
}
