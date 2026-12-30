# Use the exemption id instead of rule_id when several addresses share a rule.
data "terrakube_policy_exemption" "by_rule" {
  organization = "my-organization"
  rule_id      = "azure_apim_no_public_network"
}

output "exemption_expires_at" {
  value = data.terrakube_policy_exemption.by_rule.expires_at
}

output "exemption_resource_address" {
  value = data.terrakube_policy_exemption.by_rule.resource_address
}
