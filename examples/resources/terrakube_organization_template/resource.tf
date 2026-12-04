data "terrakube_organization" "org" {
  name = "my-organization"
}

# Plan, wait for a member of platform-team to approve, then apply.
resource "terrakube_organization_template" "plan_approve_apply" {
  name            = "plan-approve-apply"
  organization_id = data.terrakube_organization.org.id
  description     = "Plan, then apply after approval"
  version         = "1.0.0"
  content         = <<EOF
flow:
  - type: "terraformPlan"
    name: "Plan"
    step: 100
  - type: "approval"
    name: "Approve"
    step: 150
    team: "platform-team"
  - type: "terraformApply"
    name: "Apply"
    step: 200
EOF
}
