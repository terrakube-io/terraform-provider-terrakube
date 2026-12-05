data "terrakube_organization" "org" {
  name = "my-organization"
}

# An executor running in your own network. Workspaces use it through agent_id.
resource "terrakube_self_hosted_agent" "private_network" {
  name            = "private-network"
  organization_id = data.terrakube_organization.org.id
  description     = "Executor inside the private network, for runs that reach internal services"
  url             = "http://terrakube-executor.internal:8090"
}
