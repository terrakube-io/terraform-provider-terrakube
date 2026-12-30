data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_policy_set" "blast_radius" {
  organization = data.terrakube_organization.org.name
  name         = "blast-radius-guardrails"
}

data "terrakube_workspace" "api_gateway" {
  name         = "api-gateway"
  organization = data.terrakube_organization.org.name
}

# Exempt one exact instance in this workspace until the waiver expires.
# Use an API and executors that support resource-scoped exemptions.
# Keep the address in the configuration when importing or editing this exemption.
resource "terrakube_policy_exemption" "apim_gateway_exemption" {
  organization_id  = data.terrakube_organization.org.id
  policy_set_id    = data.terrakube_policy_set.blast_radius.id
  resource_address = "module.integration.azurerm_api_management.gateway[0]"
  rule_id          = "azure_apim_no_public_network"
  ticket_reference = "SEC-8842"
  justification    = "Approved third-party integration gateway for Partner Corp per architectural review"
  expires_at       = "2027-06-30T23:59:59Z"
  workspace_id     = data.terrakube_workspace.api_gateway.id
}
