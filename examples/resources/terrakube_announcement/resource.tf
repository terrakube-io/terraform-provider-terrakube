data "terrakube_organization" "org" {
  name = "my-organization"
}

resource "terrakube_announcement" "example" {
  organization_id = data.terrakube_organization.org.id
  title           = "Maintenance window"
  message         = "Workspace runs will pause during maintenance."
  severity        = "WARNING"
  active          = true
  dismissible     = true
}
