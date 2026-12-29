data "terrakube_organization" "org" {
  name = "my-organization"
}

variable "public_key" {
  type        = string
  description = "ASCII-armored OpenPGP public key for provider releases."
}

resource "terrakube_provider_signing_key" "example" {
  organization_id = data.terrakube_organization.org.id
  ascii_armor     = var.public_key
  description     = "Public signing key for Terraform provider releases"
}
