data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_self_hosted_agent" "example" {
  organization_id = data.terrakube_organization.org.id
  name            = "agent"
}

resource "terrakube_default_agent" "example" {
  organization_id = data.terrakube_organization.org.id
  agent_id        = data.terrakube_self_hosted_agent.example.id
}
