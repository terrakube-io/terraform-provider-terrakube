variable "description" {
  type = string
}

# The tests run as a member of TERRAKUBE_ADMIN, with a personal access token that expires after six
# hours. A token created with it can't outlive it, so this one lasts an hour.
resource "terrakube_team_token" "test" {
  team_name   = "TERRAKUBE_ADMIN"
  description = var.description
  days        = 0
  hours       = 1
  minutes     = 0
}
