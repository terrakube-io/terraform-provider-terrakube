# Every new organization gets default templates, such as "Plan and apply" and "Plan". A template
# is the job a run executes.
data "terrakube_organization_template" "plan_and_apply" {
  organization_id = terrakube_organization.platform.id
  name            = "Plan and apply"
}
