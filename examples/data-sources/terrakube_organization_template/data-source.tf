data "terrakube_organization" "org" {
  name = "my-organization"
}

# Every new organization has a "Plan and apply" template.
data "terrakube_organization_template" "plan_and_apply" {
  name            = "Plan and apply"
  organization_id = data.terrakube_organization.org.id
}
