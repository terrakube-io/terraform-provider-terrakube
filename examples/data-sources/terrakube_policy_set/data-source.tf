data "terrakube_policy_set" "blast_radius" {
  organization = "my-organization"
  name         = "blast-radius-guardrails"
}

output "policy_set_enforcement_level" {
  value = data.terrakube_policy_set.blast_radius.enforcement_level
}
