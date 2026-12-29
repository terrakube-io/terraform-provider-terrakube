resource "terrakube_announcement" "example" {
  organization_id = terrakube_organization.example.id
  title           = "Maintenance window"
  message         = "Workspace runs will pause during maintenance."
  severity        = "WARNING"
  active          = true
  dismissible     = true
}
