resource "terrakube_default_agent" "example" {
  organization_id = terrakube_organization.example.id
  agent_id        = terrakube_self_hosted_agent.example.id
}
