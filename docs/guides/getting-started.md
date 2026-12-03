---
page_title: "Getting started"
subcategory: ""
description: |-
  Create an organization, a project, a VCS workspace, its variables and a webhook with the Terrakube provider.
---

# Getting started

This guide builds a workspace that runs OpenTofu from a GitHub repository, step by step. Each
step is one file of the configuration; together they form a complete configuration you can
apply. The order is: an organization, a project, a template, a VCS connection, a workspace, its
variables, and a webhook that starts runs when you push.

Configure the provider first, as described in [Authentication](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs#authentication). The
examples use `TERRAKUBE_ENDPOINT` and `TERRAKUBE_TOKEN`, so the `provider` block is empty.

## 1. Organization and team

An organization holds everything else. Permissions in Terrakube are per organization and per
team: the groups in your token can create an organization, but managing workspaces, VCS
connections or variables inside it needs a team named after one of your groups, with the matching
`manage_*` permissions. Create that team in the same configuration.

```terraform
resource "terrakube_organization" "platform" {
  name           = "platform"
  description    = "Infrastructure managed by the platform team"
  execution_mode = "remote"
}

# Your token's groups can create organizations, but managing anything inside one needs a team
# with the group's name and the matching permissions in that organization.
resource "terrakube_team" "platform_admins" {
  organization_id   = terrakube_organization.platform.id
  name              = "TERRAKUBE_ADMIN"
  manage_workspace  = true
  manage_template   = true
  manage_vcs        = true
  manage_collection = true
  manage_state      = true
  manage_job        = true
}
```

Replace `TERRAKUBE_ADMIN` with a group from your token.

## 2. Project

A project groups related workspaces. It is optional, but it lets you give a team access to all of
them at once with `terrakube_project_access`.

```terraform
resource "terrakube_project" "network" {
  depends_on      = [terrakube_team.platform_admins]
  organization_id = terrakube_organization.platform.id
  name            = "network"
  description     = "VPCs, subnets and DNS"
}
```

## 3. Template

A template defines the job a run executes, such as plan and then apply. Every new organization
gets default templates, so read one with a data source instead of writing your own.

```terraform
# Every new organization gets default templates, such as "Plan and apply" and "Plan". A template
# is the job a run executes.
data "terrakube_organization_template" "plan_and_apply" {
  organization_id = terrakube_organization.platform.id
  name            = "Plan and apply"
}
```

## 4. VCS connection

A VCS connection lets Terrakube read private repositories and register webhooks. This one uses a
GitHub OAuth app. The client secret goes through a [write-only argument](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs/guides/write-only-arguments),
so it never reaches the state.

```terraform
variable "github_client_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_vcs" "github" {
  depends_on      = [terrakube_team.platform_admins]
  organization_id = terrakube_organization.platform.id
  name            = "github"
  description     = "GitHub OAuth app"
  vcs_type        = "GITHUB"
  endpoint        = "https://github.com"
  api_url         = "https://api.github.com"
  client_id       = "Iv1.0123456789abcdef"

  # Write-only: sent to Terrakube, never stored in the plan or the state.
  client_secret_wo         = var.github_client_secret
  client_secret_wo_version = 1
}
```

After the apply, the connection's `status` is `PENDING`. Open its `connect_url` in a browser and
authorize the app; Terrakube can't clone private repositories or register webhooks until then.

## 5. Workspace

A VCS workspace runs the configuration in a folder of a repository. `vcs_id` is the connection from
the previous step; leave it out for a public repository.

```terraform
resource "terrakube_workspace_vcs" "network_prod" {
  organization_id = terrakube_organization.platform.id
  project_id      = terrakube_project.network.id
  name            = "network-prod"
  description     = "Production network"
  repository      = "https://github.com/example-org/network.git"
  branch          = "main"
  folder          = "/environments/prod"
  vcs_id          = terrakube_vcs.github.id
  template_id     = data.terrakube_organization_template.plan_and_apply.id
  execution_mode  = "remote"
  iac_type        = "tofu"
  iac_version     = "1.12.5"
}
```

## 6. Variables

`TERRAFORM` variables are passed to the configuration as input variables. `ENV` variables are set
in the environment of the run, which is how most providers read credentials. Use `value_wo` for a
secret, so it is sent to Terrakube but never stored in the state.

```terraform
# A Terraform variable: the configuration in the repository reads it as var.region.
resource "terrakube_workspace_variable" "region" {
  organization_id = terrakube_organization.platform.id
  workspace_id    = terrakube_workspace_vcs.network_prod.id
  key             = "region"
  value           = "eu-west-1"
  description     = "Region to deploy to"
  category        = "TERRAFORM"
  sensitive       = false
  hcl             = false
}

# An environment variable for the run. Secrets go in value_wo, which must be sensitive.
variable "cloud_api_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "terrakube_workspace_variable" "cloud_api_token" {
  organization_id  = terrakube_organization.platform.id
  workspace_id     = terrakube_workspace_vcs.network_prod.id
  key              = "CLOUD_API_TOKEN"
  value_wo         = var.cloud_api_token
  value_wo_version = 1
  description      = "Token for the cloud provider"
  category         = "ENV"
  sensitive        = true
  hcl              = false
}
```

## 7. Webhook

Creating a VCS workspace doesn't register a webhook in the repository, so a push doesn't start a
run yet. Add a webhook and the events that should start a run. The VCS connection must be
authorized first, since Terrakube registers the webhook through it.

```terraform
# Creating a VCS workspace doesn't register a webhook in the repository. Add one to start runs
# on pushes and pull requests.
resource "terrakube_workspace_webhook_v2" "network_prod" {
  organization_id = terrakube_organization.platform.id
  workspace_id    = terrakube_workspace_vcs.network_prod.id
}

resource "terrakube_workspace_webhook_event" "push_main" {
  webhook_id  = terrakube_workspace_webhook_v2.network_prod.id
  event       = "PUSH"
  branch      = ["main"]
  path        = ["^environments/prod/.*\\.tf$"]
  priority    = 100
  template_id = data.terrakube_organization_template.plan_and_apply.id
}
```

## Apply it

Set the two secrets as environment variables, so they don't end up in a file, and apply:

```shell
export TF_VAR_github_client_secret="..."
export TF_VAR_cloud_api_token="..."
terraform apply   # or: tofu apply
```

## Next steps

- Give other teams access with `terrakube_workspace_access` or `terrakube_project_access`.
- Run a pull request plan with a second `terrakube_workspace_webhook_event` for `PULL_REQUEST`
  events and the default "Plan" template.
- Read the outputs of this workspace from another one with the `terrakube_output` ephemeral
  resource.
- Bring objects you created in the UI under management, as described in
  [Importing resources](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs/guides/importing-resources).
