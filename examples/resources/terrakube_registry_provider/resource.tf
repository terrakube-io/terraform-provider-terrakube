data "terrakube_organization" "org" {
  name = "my-organization"
}

# Mirror a provider from the public registry (Terrakube 2.30.0+). Terrakube keeps
# its versions up to date.
resource "terrakube_registry_provider" "aws" {
  organization_id    = data.terrakube_organization.org.id
  name               = "aws"
  description        = "AWS provider mirrored from the public registry"
  imported           = true
  registry_namespace = "hashicorp"
}

# Host the packages yourself. The version and implementation examples use
# this provider to register releases and their download URLs manually.
resource "terrakube_registry_provider" "internal" {
  organization_id = data.terrakube_organization.org.id
  name            = "internal"
  description     = "Provider for our internal platform"
}

# Terrakube 2.35+ can host the packages. Use a separate provider because
# changing hosted forces replacement and can delete existing releases.
# Register the public key with terrakube_provider_signing_key and upload
# signed releases. Terrakube creates the versions and implementations.
# https://github.com/terrakube-io/terrakube/blob/main/docs/ops/registry-provider-publishing.md
resource "terrakube_registry_provider" "platform" {
  organization_id = data.terrakube_organization.org.id
  name            = "platform"
  description     = "Signed packages hosted in Terrakube"
  hosted          = true
}
