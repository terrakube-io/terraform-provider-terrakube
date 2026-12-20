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
trusts through a federated credential (see `terrakube_federated_credential`), such as GitHub Actions or
GitLab CI, so a pipeline needs no long-lived Terrakube secret. Set `identity_token_environment_variable_name`
to the name of the environment variable that holds the token. The token is read only from that variable:
`token` and `TERRAKUBE_TOKEN` are not used.

A token acts as the team whose name matches the federated credential that accepts it. To let GitHub
Actions runs on the main branch of one repository manage Terrakube, create a federated credential for
GitHub's issuer, a claim condition that names the repository and branch, and a team of the same name:

```terraform
data "terrakube_organization" "org" {
  name = "my-organization"
}

# Trust GitHub Actions tokens issued for this audience...
resource "terrakube_federated_credential" "github" {
  name       = "github-terrakube-config"
  issuer_url = "https://token.actions.githubusercontent.com"
  audience   = "terrakube"
}

# ...but only from the main branch of one repository. A token from a pull request
# or another branch has a different subject, so it is not accepted.
resource "terrakube_federated_credential_claim" "main_branch" {
  federated_credential_id = terrakube_federated_credential.github.id
  claim_key               = "sub"
  claim_value             = "repo:my-org/terrakube-config:ref:refs/heads/main"
}

# A token the credential accepts acts as the team with the same name.
resource "terrakube_team" "github" {
  name            = terrakube_federated_credential.github.name
  organization_id = data.terrakube_organization.org.id
  role            = "write" # can manage workspaces
}
```

In the workflow, request a token for that audience and put it in an environment variable:

```yaml
permissions:
  id-token: write # lets the job request an OIDC token
  contents: read

steps:
  # ...
  - name: Get a Terrakube token
    run: |
      token=$(curl -sSf -H "Authorization: bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" \
        "$ACTIONS_ID_TOKEN_REQUEST_URL&audience=terrakube" | jq -r .value)
      echo "::add-mask::$token"
      echo "TERRAKUBE_OIDC_TOKEN=$token" >> "$GITHUB_ENV"
  - run: terraform apply -auto-approve
```

Then point the provider at that variable:

```terraform
# Authenticate with an OIDC token that a Terrakube federated credential trusts,
# instead of an API token. The CI job puts the token in this variable.
provider "terrakube" {
  endpoint                                 = "https://terrakube-api.example.com"
  identity_token_environment_variable_name = "TERRAKUBE_OIDC_TOKEN"
}
```

The provider reads the token once, when Terraform configures it, and does not refresh it. Terrakube
checks the token's expiry on every request, so a long apply fails if the token expires before it ends.

In GitLab CI, the `id_tokens` keyword puts a token straight into a variable. A Terrakube run cannot issue
a token for the provider yet; see [terrakube#3822](https://github.com/terrakube-io/terrakube/issues/3822).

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
- `identity_token_environment_variable_name` (String) Name of an environment variable holding an OIDC token from an identity provider that a Terrakube federated credential trusts, such as a token a GitHub Actions or GitLab CI job requests. The provider sends that token instead of an API token, so a pipeline needs no long-lived secret. When set, the token is read only from this variable: `token` and `TERRAKUBE_TOKEN` are not used, and setting `token` as well is an error.
- `insecure_http_client` (Boolean) Disable https certificate validation, default is `false`.
- `token` (String, Sensitive) Access Token generated in Terrakube UI (https://docs.terrakube.io/user-guide/organizations/api-tokens), can also be specificed with environment variable `TERRAKUBE_TOKEN`.
