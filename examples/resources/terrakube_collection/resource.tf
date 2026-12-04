data "terrakube_organization" "org" {
  name = "my-organization"
}

# Variables shared by every AWS workspace. When two collections set the same
# key, the one with the higher priority wins.
resource "terrakube_collection" "aws_defaults" {
  name            = "aws-defaults"
  organization_id = data.terrakube_organization.org.id
  description     = "Region and tags for workspaces that deploy to AWS"
  priority        = 10
}
