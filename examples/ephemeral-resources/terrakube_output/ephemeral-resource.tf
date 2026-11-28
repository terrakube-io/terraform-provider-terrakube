# Read the outputs of the "database" workspace without saving them in the plan or the state.
ephemeral "terrakube_output" "database" {
  organization = "my-organization"
  workspace    = "database"
}

data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_workspace" "app" {
  organization = data.terrakube_organization.org.name
  name         = "app"
}

# Pass a sensitive output on to another workspace through a write-only argument, so it is not
# stored in this configuration's state either. Bump value_wo_version to send a new value.
resource "terrakube_workspace_variable" "db_password" {
  organization_id  = data.terrakube_organization.org.id
  workspace_id     = data.terrakube_workspace.app.id
  key              = "db_password"
  description      = "Database password from the database workspace"
  value_wo         = ephemeral.terrakube_output.database.values.password
  value_wo_version = 1
  category         = "TERRAFORM"
  sensitive        = true
  hcl              = false
}
