data "terrakube_organization" "org" {
  name = "my-organization"
}

output "organization_id" {
  value = data.terrakube_organization.org.id
}
