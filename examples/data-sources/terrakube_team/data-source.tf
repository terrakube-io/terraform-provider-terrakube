data "terrakube_team" "platform" {
  name         = "platform-team"
  organization = "my-organization"
}

output "platform_team_role" {
  value = data.terrakube_team.platform.role
}
