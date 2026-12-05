# A token for the CI pipeline, valid for 30 days. The value is in the state;
# read it with terraform output -raw ci_token.
#
# Terrakube 2.34.0+ limits who can create team tokens. The provider's token
# must belong to a member of the team, and can't be a team token. With a
# personal access token, the server needs TokenAllowPatIssuance=true, and the
# new token can't expire after the personal access token does.
resource "terrakube_team_token" "ci" {
  description = "CI pipeline"
  team_name   = "platform-team"
  days        = 30
  hours       = 0
  minutes     = 0
}

output "ci_token" {
  value     = terrakube_team_token.ci.value
  sensitive = true
}
