resource "terrakube_project" "network" {
  depends_on      = [terrakube_team.platform_admins]
  organization_id = terrakube_organization.platform.id
  name            = "network"
  description     = "VPCs, subnets and DNS"
}
