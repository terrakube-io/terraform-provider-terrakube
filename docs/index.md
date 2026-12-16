---
page_title: "terrakube Provider"
description: |-
  Manage Terrakube organizations, workspaces, teams, policies and their settings as code.
---

# terrakube Provider

Use the Terrakube provider to manage [Terrakube](https://docs.terrakube.io) as code: organizations, projects,
workspaces and their variables, teams and access, VCS connections, modules, policies and notifications.

New to the provider? [Getting started](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs/guides/getting-started) builds a VCS workspace with
its variables and a webhook, step by step.

The provider talks to the Terrakube API, so it needs the API endpoint and a token. Each Terrakube server
version is supported by specific provider releases; see
[Supported Terrakube versions](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs/guides/compatibility).

## Example Usage

```terraform
terraform {
  required_providers {
    terrakube = {
      source = "terrakube-io/terrakube"
    }
  }
}

# Reads the API endpoint and token from the TERRAKUBE_ENDPOINT and
# TERRAKUBE_TOKEN environment variables.
provider "terrakube" {}
```

```shell
export TERRAKUBE_ENDPOINT="https://terrakube-api.example.com"
export TERRAKUBE_TOKEN="..."
terraform plan
```

## Authentication

The provider needs two values. Set them with environment variables, or in the `provider` block.

| Setting | Environment variable | Value |
|---|---|---|
| `endpoint` | `TERRAKUBE_ENDPOINT` | The URL of the Terrakube **API**, not the UI. For example `https://terrakube-api.example.com`. |
| `token` | `TERRAKUBE_TOKEN` | A Terrakube API token. |

The provider can use two kinds of token:

- **Personal token.** Acts as the user who created it, with that user's permissions. Create one in the
  Terrakube UI: open the profile menu (top right), choose **User Settings**, then **Tokens**. See
  [API tokens](https://docs.terrakube.io/user-guide/organizations/api-tokens).
- **Team token.** Acts as a team, with only the permissions that team has in the organization. Use one
  for CI and other automation, so a pipeline doesn't run with a person's access. You can only create
  one for a team you belong to, in the Terrakube UI or with the `terrakube_team_token` resource.

Don't put the token in your configuration. If you need to set it in the `provider` block, pass it in
through a variable. With Terraform 1.10 or later, or OpenTofu 1.11 or later, make the variable
`ephemeral` so the token is never written to the plan or state:

```terraform
variable "terrakube_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

provider "terrakube" {
  endpoint = "https://terrakube-api.example.com"
  token    = var.terrakube_token
}
```

### Workload identity

Instead of an API token, the provider can send an OIDC token from an identity provider that Terrakube
trusts through a federated credential (see `terrakube_federated_credential`). The token acts as the team
whose name matches the federated credential's name. Set `identity_token_environment_variable_name` to the name
of the environment variable that holds the token. The token is read only from that variable: `token`
and `TERRAKUBE_TOKEN` are not used.

A Terrakube run can authenticate with its own workload identity token, so a workspace that manages
Terrakube needs no long-lived secret. Set `TERRAKUBE_WORKLOAD_IDENTITY_AUDIENCE_TERRAKUBE` on the
workspace, and Terrakube puts a fresh token for each step in `TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE`.
Create a federated credential with Terrakube's workload identity issuer and that audience, with claim
conditions that name the workspace, and a team of the same name:

```terraform
data "terrakube_organization" "org" {
  name = "my-organization"
}

data "terrakube_workspace" "manager" {
  name         = "terrakube-manager"
  organization = data.terrakube_organization.org.name
}

# Terrakube issues the workspace's token for this audience.
resource "terrakube_workspace_variable" "terrakube_audience" {
  organization_id = data.terrakube_organization.org.id
  workspace_id    = data.terrakube_workspace.manager.id
  key             = "TERRAKUBE_WORKLOAD_IDENTITY_AUDIENCE_TERRAKUBE"
  value           = "terrakube-manager"
  description     = "Audience of the workload identity token the terrakube provider sends"
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

# Trust tokens from Terrakube's workload identity issuer for that audience...
resource "terrakube_federated_credential" "manager" {
  name = "terrakube-manager"
  # The API's URL, unless the server overrides the dynamic credentials hostname.
  issuer_url = "https://terrakube-api.example.com"
  audience   = terrakube_workspace_variable.terrakube_audience.value
}

# ...but only this workspace's.
resource "terrakube_federated_credential_claim" "manager_workspace" {
  federated_credential_id = terrakube_federated_credential.manager.id
  claim_key               = "sub"
  claim_value             = "organization:my-organization:workspace:terrakube-manager"
}

# A token the credential accepts acts as the team with the same name.
resource "terrakube_team" "manager" {
  name            = terrakube_federated_credential.manager.name
  organization_id = data.terrakube_organization.org.id
  role            = "write" # can manage workspaces
}
```

Then point the workspace's provider at the token:

```terraform
# In a Terrakube run, authenticate with the run's own workload identity token
# instead of an API token. Terrakube puts the token in this variable when the
# workspace sets TERRAKUBE_WORKLOAD_IDENTITY_AUDIENCE_TERRAKUBE.
provider "terrakube" {
  endpoint                                 = "https://terrakube-api.example.com"
  identity_token_environment_variable_name = "TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE"
}
```

To run the same configuration outside Terrakube, export that variable with a token yourself.

`insecure_http_client` turns off TLS certificate checks. Use it only to test against a server with a
self-signed certificate.

## Secrets

Arguments that hold secrets, such as variable values, VCS client secrets and SSH private keys, have a
write-only version (`*_wo`) that is never stored in state. See
[Write-only arguments](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs/guides/write-only-arguments).

To bring existing Terrakube objects under management, see
[Importing resources](https://registry.terraform.io/providers/terrakube-io/terrakube/latest/docs/guides/importing-resources).

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `endpoint` (String) Terrakube API Endpoint. Example: https://terrakube-api.minikube.net, can also be specified with environment variable `TERRAKUBE_ENDPOINT`.
- `identity_token_environment_variable_name` (String) Name of an environment variable holding an OIDC token from an identity provider that a Terrakube federated credential trusts, for example `TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE` in a Terrakube run. The provider sends that token instead of an API token, so a run needs no long-lived secret. When set, the token is read only from this variable: `token` and `TERRAKUBE_TOKEN` are not used, and setting `token` as well is an error.
- `insecure_http_client` (Boolean) Disable https certificate validation, default is `false`.
- `token` (String, Sensitive) Access Token generated in Terrakube UI (https://docs.terrakube.io/user-guide/organizations/api-tokens), can also be specificed with environment variable `TERRAKUBE_TOKEN`.
